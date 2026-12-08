//go:build e2e

/*
Copyright 2026 Infisical Inc.
*/

package e2e

import (
	"context"
	"testing"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
)

// TestOIDCAuth checks that the provider logs in to Infisical with OIDC auth,
// as the identity INFISICAL_OIDC_IDENTITY_ID with a GitHub Actions OIDC token
// that the provider reads from /var/run/secrets/infisical/token. run.sh
// creates the ProviderConfigs:
//
//   - "oidc", cluster scoped, with the identity in a Secret.
//   - "oidc-injected", cluster scoped, with credentials.source
//     InjectedIdentity and spec.identityID.
//   - "oidc-injected", a ClusterProviderConfig of the namespaced API group,
//     also with InjectedIdentity.
//
// Each subtest creates a Project with one of them, waits until it is Ready,
// and deletes it. The last subtest checks spec.organizationSlug, see
// testInjectedIdentityOrganizationSlug.
func TestOIDCAuth(t *testing.T) {
	if settings.oidcIdentityID == "" {
		t.Skip("INFISICAL_OIDC_IDENTITY_ID is not set")
	}
	injectedNamespaced := newSet(namespaced, "e2e-oidc-iin", "oidc-injected")
	injectedNamespaced.clusterProviderConfig = true
	for _, c := range []struct {
		name string
		set  *set
	}{
		{"Secret", newSet(clusterScoped, "e2e-oidc", "oidc")},
		{"InjectedIdentity/cluster", newSet(clusterScoped, "e2e-oidc-ii", "oidc-injected")},
		{"InjectedIdentity/namespaced", injectedNamespaced},
	} {
		s := c.set
		t.Run(c.name, func(t *testing.T) { s.checkProject(t) })
	}
	t.Run("InjectedIdentity/organizationSlug", testInjectedIdentityOrganizationSlug)
}

// testInjectedIdentityOrganizationSlug checks spec.organizationSlug of a
// ProviderConfig with InjectedIdentity. The OIDC identity creates a
// SubOrganization through "oidc-injected", which makes it a member of the
// sub-organization. Then:
//
//   - a ProviderConfig with InjectedIdentity and the slug of the
//     sub-organization creates a Project, so the login with the slug works;
//   - a ProviderConfig with the slug of an organization that does not exist
//     cannot log in, so the slug reaches Infisical.
func testInjectedIdentityOrganizationSlug(t *testing.T) {
	subOrganization, ok := findObject("suborganization")
	if !ok {
		t.Skip("the SubOrganization is not tested, it needs INFISICAL_E2E_PAID_PLAN=true")
	}
	parent := newSet(clusterScoped, "e2e-oidc-org", "oidc-injected")
	defer parent.delete(t, subOrganization)
	parent.create(t, subOrganization)
	parent.waitReconciled(t, subOrganization)

	scoped := newSet(clusterScoped, "e2e-oidc-org", "e2e-oidc-org-scoped")
	createInjectedIdentityProviderConfig(t, scoped.providerConfig, parent.subOrganizationSlug())
	scoped.checkProject(t)

	unknown := newSet(clusterScoped, "e2e-oidc-nor", "e2e-oidc-org-unknown")
	createInjectedIdentityProviderConfig(t, unknown.providerConfig, "e2e-no-such-org-"+settings.runID)
	project := objectByFile("project")
	defer unknown.deleteLoginProject(t, project)
	unknown.create(t, project)
	waitFor(t, loginTimeout, func() (bool, string) {
		u, err := unknown.get(context.Background(), project)
		if err != nil {
			return false, err.Error()
		}
		if ready, _ := condition(u, "Ready"); ready == "True" {
			t.Fatal("the Project became Ready through a ProviderConfig whose organizationSlug names no organization")
		}
		synced, msg := condition(u, "Synced")
		if synced == "False" {
			t.Logf("the login with an unknown organizationSlug failed as expected: %s", msg)
			return true, ""
		}
		return false, "Synced=" + synced + " " + msg
	})
}

// createInjectedIdentityProviderConfig creates a cluster scoped ProviderConfig
// that logs in with InjectedIdentity as INFISICAL_OIDC_IDENTITY_ID, scoped to
// the organization slug.
func createInjectedIdentityProviderConfig(t *testing.T, name, organizationSlug string) {
	t.Helper()
	providerConfig := newSet(clusterScoped, "", "").providerConfigObject(name)
	providerConfig.SetLabels(map[string]string{runLabel: settings.runID})
	providerConfig.Object["spec"] = map[string]any{
		"host":             settings.infisicalHost,
		"identityID":       settings.oidcIdentityID,
		"organizationSlug": organizationSlug,
		"credentials":      map[string]any{"source": "InjectedIdentity"},
	}
	if err := kube.Create(context.Background(), providerConfig); err != nil && !apierrors.IsAlreadyExists(err) {
		t.Fatalf("cannot create the ProviderConfig %s: %v", name, err)
	}
	deleteOnCleanup(t, providerConfig)
	t.Logf("created the ProviderConfig %s with InjectedIdentity and organizationSlug %s", name, organizationSlug)
}
