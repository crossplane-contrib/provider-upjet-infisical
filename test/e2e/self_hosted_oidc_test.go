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

// TestSelfHostedOIDC checks OIDC auth on a cluster you run yourself, as
// docs/AUTHENTICATION.md describes it: the provider pod gets a projected
// service account token with the audience infisical, and Infisical fetches
// the keys of the service account issuer of the cluster. run.sh creates the
// kind cluster with an issuer in S3, publishes its discovery document and
// keys there, and restarts the provider with INFISICAL_OIDC_TOKEN_PATH set
// to the projected token.
//
// With the ProviderConfig of the tests, the test creates an Identity whose
// OIDC auth trusts that issuer and the service account of the provider pod.
// Then a ProviderConfig with credentials.source InjectedIdentity, logging in
// as that identity, creates a Project.
func TestSelfHostedOIDC(t *testing.T) {
	if settings.selfHostedOIDCIssuer == "" || settings.providerServiceAccount == "" {
		t.Skip("INFISICAL_E2E_SELF_HOSTED_OIDC_ISSUER or INFISICAL_E2E_PROVIDER_SERVICE_ACCOUNT is not set")
	}
	ctx := context.Background()
	s := newSet(clusterScoped, "e2e-shoidc", "default")
	identity := object{file: "identity", name: "identity", shortGroup: identityGroup, kind: "Identity"}
	oidcAuth := object{file: "oidcauth-self-hosted", name: "oidc-auth", shortGroup: identityGroup, kind: "OidcAuth"}
	defer s.delete(t, identity)
	s.create(t, identity)
	s.waitReconciled(t, identity)
	defer s.delete(t, oidcAuth)
	s.create(t, oidcAuth)
	s.waitReconciled(t, oidcAuth)

	u, err := s.get(ctx, identity)
	if err != nil {
		t.Fatalf("cannot get the Identity: %v", err)
	}
	identityID, err := fieldString(u, "status.atProvider.id")
	if err != nil || identityID == "" {
		t.Fatalf("the Identity reports no status.atProvider.id: %v", err)
	}

	login := newSet(clusterScoped, "e2e-shoidc", "e2e-shoidc-login")
	providerConfig := login.providerConfigObject(login.providerConfig)
	providerConfig.SetLabels(map[string]string{runLabel: settings.runID})
	providerConfig.Object["spec"] = map[string]any{
		"host":        settings.infisicalHost,
		"identityID":  identityID,
		"credentials": map[string]any{"source": "InjectedIdentity"},
	}
	if err := kube.Create(ctx, providerConfig); err != nil && !apierrors.IsAlreadyExists(err) {
		t.Fatalf("cannot create the ProviderConfig %s: %v", login.providerConfig, err)
	}
	deleteOnCleanup(t, providerConfig)
	t.Logf("created the ProviderConfig %s, which logs in as the identity %s with the projected service account token", login.providerConfig, identityID)
	login.checkProject(t)
}
