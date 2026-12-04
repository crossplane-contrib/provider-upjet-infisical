//go:build e2e

/*
Copyright 2026 Infisical Inc.
*/

package e2e

import (
	"context"
	"encoding/json"
	"testing"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// providerCredentialsSecret is the Secret with the credentials of the
// ProviderConfigs that run.sh creates, in the provider namespace and in the
// test namespace.
const providerCredentialsSecret = "e2e-provider-creds"

// subOrganizationSlug returns the slug of the SubOrganization of the set.
func (s *set) subOrganizationSlug() string {
	return s.prefix + "-" + settings.runID + "-sub"
}

// subOrganizationProviderConfig returns the name of the ProviderConfig whose
// logins are scoped to the SubOrganization of the set.
func (s *set) subOrganizationProviderConfig() string {
	return s.prefix + "-sub-organization"
}

// createSubOrganizationProviderConfig creates a ProviderConfig with the
// credentials of the tests and auth.organization_slug set to the
// SubOrganization of the set. Infisical links a SubOrganizationGroup into the
// organization of the session, so the SubOrganizationGroup uses it.
func (s *set) createSubOrganizationProviderConfig(t *testing.T) {
	t.Helper()
	ctx := context.Background()

	secret := &corev1.Secret{}
	if err := kube.Get(ctx, types.NamespacedName{Namespace: s.secretNamespace(), Name: providerCredentialsSecret}, secret); err != nil {
		t.Fatalf("cannot get the Secret %s: %v", providerCredentialsSecret, err)
	}
	creds := map[string]any{}
	if err := json.Unmarshal(secret.Data["credentials"], &creds); err != nil {
		t.Fatalf("cannot parse the credentials of %s: %v", providerCredentialsSecret, err)
	}
	auth, ok := creds["auth"].(map[string]any)
	if !ok {
		t.Fatalf("the credentials of %s have no auth object", providerCredentialsSecret)
	}
	auth["organization_slug"] = s.subOrganizationSlug()
	scopedCreds, err := json.Marshal(creds)
	if err != nil {
		t.Fatal(err)
	}
	secretName := s.subOrganizationProviderConfig() + "-creds"
	s.createKubernetesSecretData(t, secretName, map[string]string{"credentials": string(scopedCreds)})

	defaultProviderConfig := s.providerConfigObject(s.providerConfig)
	if err := kube.Get(ctx, client.ObjectKeyFromObject(defaultProviderConfig), defaultProviderConfig); err != nil {
		t.Fatalf("cannot get the ProviderConfig %s: %v", s.providerConfig, err)
	}
	host, _, _ := unstructured.NestedString(defaultProviderConfig.Object, "spec", "host")

	providerConfig := s.providerConfigObject(s.subOrganizationProviderConfig())
	providerConfig.SetLabels(map[string]string{runLabel: settings.runID})
	providerConfig.Object["spec"] = map[string]any{
		"host": host,
		"credentials": map[string]any{
			"source": "Secret",
			"secretRef": map[string]any{
				"name":      secretName,
				"namespace": s.secretNamespace(),
				"key":       "credentials",
			},
		},
	}
	if err := kube.Create(ctx, providerConfig); err != nil && !apierrors.IsAlreadyExists(err) {
		t.Fatalf("cannot create the ProviderConfig %s: %v", s.subOrganizationProviderConfig(), err)
	}
	t.Logf("created the ProviderConfig %s for the sub-organization %s", s.subOrganizationProviderConfig(), s.subOrganizationSlug())
}

// providerConfigObject returns an empty ProviderConfig of the scope of the
// set: cluster scoped, or in the test namespace.
func (s *set) providerConfigObject(name string) *unstructured.Unstructured {
	u := &unstructured.Unstructured{}
	if s.scope == namespaced {
		u.SetAPIVersion(namespacedRootGroup + "/" + apiVersion)
		u.SetNamespace(testNamespace)
	} else {
		u.SetAPIVersion(clusterRootGroup + "/" + apiVersion)
	}
	u.SetKind("ProviderConfig")
	u.SetName(name)
	return u
}
