//go:build e2e

/*
Copyright 2026 Infisical Inc.
*/

package e2e

import (
	"testing"
)

// TestOIDCAuth checks that the provider logs in to Infisical with OIDC auth.
// run.sh creates the cluster scoped ProviderConfig "oidc", which logs in as
// the identity INFISICAL_OIDC_IDENTITY_ID with a GitHub Actions OIDC token
// that the provider reads from /var/run/secrets/infisical/token. The test
// creates a Project with that ProviderConfig, waits until it is Ready, and
// deletes it.
func TestOIDCAuth(t *testing.T) {
	if settings.oidcIdentityID == "" {
		t.Skip("INFISICAL_OIDC_IDENTITY_ID is not set")
	}
	s := newSet(clusterScoped, "e2e-oidc", "oidc")
	project := objectByFile("project")
	defer s.delete(t, project, false)

	s.create(t, project)
	s.waitReconciled(t, project)
	checkExternalName(t, s, project)
}
