//go:build e2e

/*
Copyright 2026 Infisical Inc.
*/

package e2e

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	// tokenAuthTokenKey is the key of the token in the connection Secret of
	// the TokenAuthToken.
	tokenAuthTokenKey = "attribute.token"
	// loginTimeout is how long a Project may take to become Ready through a
	// ProviderConfig of a login test. A Project whose login Infisical rejects
	// never becomes Ready, so this is shorter than reconcileTimeout.
	loginTimeout = 5 * time.Minute
)

// testLogins checks the login methods of the provider that the
// ProviderConfig of the tests does not use. Each subtest creates a
// ProviderConfig that logs in with the method, creates a Project with it,
// waits until the Project is Ready, and deletes it:
//
//   - Token Auth, with the token of the TokenAuthToken of the set.
//   - Kubernetes Auth, as the identity of the KubernetesAuth of the set, with
//     the service account token of the provider pod. Infisical reviews the
//     token with the Kubernetes API of the test cluster, through the gateway
//     of the test. Only cluster scoped ProviderConfigs can use Kubernetes
//     Auth, so the namespaced set uses a ClusterProviderConfig.
//
// It runs after the objects of the set are reconciled.
func (s *set) testLogins(t *testing.T) {
	t.Run("TokenAuth", func(t *testing.T) {
		t.Parallel()
		tokenAuthToken, ok := findObject("tokenauthtoken")
		if !ok {
			t.Skip("the TokenAuthToken is not tested")
		}
		s.requireReady(t, tokenAuthToken)
		token := s.connectionValue(t, s.prefix+"-token-auth-token", tokenAuthTokenKey)
		s.checkLogin(t, "tok", false, map[string]any{"token": token})
	})
	t.Run("KubernetesAuth", func(t *testing.T) {
		t.Parallel()
		kubernetesAuth, ok := findObject("kubernetesauth")
		if !ok {
			t.Skip("the KubernetesAuth is not tested")
		}
		s.requireReady(t, kubernetesAuth)
		identity, err := s.get(context.Background(), objectByFile("identity-kubernetes"))
		if err != nil {
			t.Fatalf("cannot get the Identity of the KubernetesAuth: %v", err)
		}
		identityID, err := fieldString(identity, "status.atProvider.id")
		if err != nil || identityID == "" {
			t.Fatalf("the Identity of the KubernetesAuth reports no status.atProvider.id: %v", err)
		}
		s.checkLogin(t, "k8s", true, map[string]any{"kubernetes": map[string]any{"identity_id": identityID}})
	})
}

// checkLogin creates a ProviderConfig whose credentials hold the auth object,
// then checks it with checkProject. A cluster scoped set uses a ProviderConfig of
// infisical.crossplane.io. A namespaced set uses a ClusterProviderConfig
// when cluster is true, else a ProviderConfig in the test namespace.
func (s *set) checkLogin(t *testing.T, suffix string, cluster bool, auth map[string]any) {
	t.Helper()
	login := newSet(s.scope, s.prefix+"-"+suffix, s.prefix+"-login-"+suffix)
	login.clusterProviderConfig = cluster && s.scope == namespaced

	creds, err := json.Marshal(map[string]any{"auth": auth})
	if err != nil {
		t.Fatal(err)
	}
	secretName := login.providerConfig + "-creds"
	login.createKubernetesSecretData(t, secretName, map[string]string{"credentials": string(creds)})
	deleteOnCleanup(t, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: secretName, Namespace: login.secretNamespace()}})

	providerConfig := login.providerConfigObject(login.providerConfig)
	providerConfig.SetLabels(map[string]string{runLabel: settings.runID})
	providerConfig.Object["spec"] = map[string]any{
		"host": settings.infisicalHost,
		"credentials": map[string]any{
			"source": "Secret",
			"secretRef": map[string]any{
				"name":      secretName,
				"namespace": login.secretNamespace(),
				"key":       "credentials",
			},
		},
	}
	if err := kube.Create(context.Background(), providerConfig); err != nil && !apierrors.IsAlreadyExists(err) {
		t.Fatalf("cannot create the %s %s: %v", providerConfig.GetKind(), login.providerConfig, err)
	}
	deleteOnCleanup(t, providerConfig)
	t.Logf("created the %s %s", providerConfig.GetKind(), login.providerConfig)
	login.checkProject(t)
}

// checkProject creates a Project with the ProviderConfig of the set, waits
// until it is Ready, and deletes it.
func (s *set) checkProject(t *testing.T) {
	t.Helper()
	project := objectByFile("project")
	defer s.deleteLoginProject(t, project)
	s.create(t, project)
	s.waitReconciledWithin(t, project, loginTimeout)
	checkExternalName(t, s, project)
}

// deleteLoginProject deletes the Project of checkProject. A Project without
// an external name was never created in Infisical, most likely because the
// login failed. The provider cannot delete it then, because it logs in for
// the delete too, so its finalizer is removed first.
func (s *set) deleteLoginProject(t *testing.T, project object) {
	t.Helper()
	ctx := context.Background()
	u, err := s.get(ctx, project)
	if apierrors.IsNotFound(err) {
		return
	}
	if err == nil && u.GetAnnotations()["crossplane.io/external-name"] == "" {
		if err := kube.Patch(ctx, u, client.RawPatch(types.MergePatchType, []byte(`{"metadata":{"finalizers":null}}`))); err != nil && !apierrors.IsNotFound(err) {
			t.Errorf("cannot remove the finalizer of the Project %s: %v", s.name(project), err)
		}
	}
	s.delete(t, project)
}

// requireReady fails the test unless the object of the set is Ready, because
// a login test needs it.
func (s *set) requireReady(t *testing.T, o object) {
	t.Helper()
	u, err := s.get(context.Background(), o)
	if err != nil {
		t.Fatalf("cannot get the %s: %v", o.kind, err)
	}
	if ready, msg := condition(u, "Ready"); ready != "True" {
		t.Fatalf("the %s is not Ready (%s %s), so the login cannot be tested", o.kind, ready, msg)
	}
}

// deleteOnCleanup deletes the object when the test and its subtests end, so
// that a cluster kept with KEEP_CLUSTER=true has no ProviderConfigs and
// Secrets of finished login tests. It does not wait: a ProviderConfig stays
// until no managed resource uses it.
func deleteOnCleanup(t *testing.T, o client.Object) {
	t.Helper()
	t.Cleanup(func() {
		if err := kube.Delete(context.Background(), o); err != nil && !apierrors.IsNotFound(err) {
			t.Logf("cannot delete %s %s: %v", o.GetObjectKind().GroupVersionKind().Kind, o.GetName(), err)
		}
	})
}

// connectionValue returns the value of the key in the connection Secret of
// an object of the set.
func (s *set) connectionValue(t *testing.T, secretName, key string) string {
	t.Helper()
	secret := &corev1.Secret{}
	if err := kube.Get(context.Background(), types.NamespacedName{Namespace: s.secretNamespace(), Name: secretName}, secret); err != nil {
		t.Fatalf("cannot get the connection Secret %s: %v", secretName, err)
	}
	value := string(secret.Data[key])
	if value == "" {
		t.Fatalf("the connection Secret %s has no %q", secretName, key)
	}
	return value
}

// providerConfigObject returns an empty ProviderConfig of the scope of the
// set: cluster scoped, a ClusterProviderConfig of the namespaced API group
// when the set uses one, or a ProviderConfig in the test namespace.
func (s *set) providerConfigObject(name string) *unstructured.Unstructured {
	u := &unstructured.Unstructured{}
	u.SetKind("ProviderConfig")
	switch {
	case s.scope != namespaced:
		u.SetAPIVersion(clusterRootGroup + "/" + apiVersion)
	case s.clusterProviderConfig:
		u.SetAPIVersion(namespacedRootGroup + "/" + apiVersion)
		u.SetKind("ClusterProviderConfig")
	default:
		u.SetAPIVersion(namespacedRootGroup + "/" + apiVersion)
		u.SetNamespace(testNamespace)
	}
	u.SetName(name)
	return u
}
