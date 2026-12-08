//go:build e2e

/*
Copyright 2026 Infisical Inc.
*/

package e2e

import (
	"testing"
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
// and deletes it.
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
		t.Run(c.name, func(t *testing.T) {
			project := objectByFile("project")
			defer s.delete(t, project)

			s.create(t, project)
			s.waitReconciled(t, project)
			checkExternalName(t, s, project)
		})
	}
}
