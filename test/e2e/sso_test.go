//go:build e2e

/*
Copyright 2026 Infisical Inc.
*/

package e2e

import (
	"os"
	"testing"
)

// TestSSO tests the kinds that exist once per organization (ssoObjects):
// create, update and delete, one after the other, in the cluster scope only.
// Runs in parallel, in CI and locally, would change the same settings, so it
// only runs while run.sh holds the SSO lock, which it reports with
// INFISICAL_E2E_SSO_LOCKED=true.
//
// It changes the SSO configuration of the organization: run it only in an
// organization without SSO. Deleting the objects deletes the OIDC
// configuration and sets the SSO settings back to their defaults.
func TestSSO(t *testing.T) {
	if os.Getenv("INFISICAL_E2E_SSO_LOCKED") != "true" {
		t.Skip("INFISICAL_E2E_SSO_LOCKED is not \"true\": run.sh did not get the SSO lock")
	}
	paid := os.Getenv("INFISICAL_E2E_PAID_PLAN") == "true"
	s := newSet(clusterScoped, "e2e-sso", "default")
	for _, o := range ssoObjects {
		t.Run(o.testName(), func(t *testing.T) {
			if o.paidPlan != "" && !paid {
				t.Skipf("needs a paid Infisical plan (%s)", o.paidPlan)
			}
			if o.kind == "SsoOidc" && settings.ssoEmailDomain == "" {
				t.Skip("INFISICAL_E2E_SSO_EMAIL_DOMAIN is not set: Infisical only accepts an SSO configuration in an organization with a verified email domain")
			}
			defer s.delete(t, o)
			s.create(t, o)
			s.waitReconciled(t, o)
			checkExternalName(t, s, o)
			s.update(t, o)
		})
	}
}
