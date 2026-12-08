/*
Copyright 2021 Upbound Inc.
*/

package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/upjet/v2/pkg/terraform"

	clusterv1beta1 "github.com/crossplane-contrib/provider-upjet-infisical/apis/cluster/v1beta1"
	namespacedv1beta1 "github.com/crossplane-contrib/provider-upjet-infisical/apis/namespaced/v1beta1"
)

const (
	// error messages
	errNoProviderConfig      = "no providerConfigRef provided"
	errGetProviderConfig     = "cannot get referenced ProviderConfig"
	errTrackUsage            = "cannot track ProviderConfig usage"
	errExtractCredentials    = "cannot extract credentials"
	errUnmarshalCredentials  = "cannot unmarshal infisical credentials as JSON"
	errNoIdentityID          = "spec.identityID is required when spec.credentials.source is InjectedIdentity"
	errPodTokenNamespacedFmt = "a namespaced ProviderConfig cannot use %s, which sends the token of the provider pod; use a ClusterProviderConfig"

	// OIDCTokenPathEnvVar names the environment variable of the provider pod
	// that overrides the path of the OIDC token file. The path is set by the
	// operator of the provider, never by the credentials Secret, so that a
	// Secret cannot make the provider send an arbitrary file to a host.
	OIDCTokenPathEnvVar = "INFISICAL_OIDC_TOKEN_PATH"
	// DefaultOIDCTokenPath is where the provider reads the OIDC token from,
	// usually a projected service account token.
	DefaultOIDCTokenPath = "/var/run/secrets/infisical/token"
	// oidcTokenEnvVarName is the environment variable the in-process
	// Terraform provider reads the OIDC token from when it logs in.
	oidcTokenEnvVarName = "INFISICAL_PROVIDER_OIDC_JWT"
)

// TerraformSetupBuilder builds a terraform.SetupFn function which returns the
// configuration of the given Terraform Plugin Framework provider. The provider
// runs in-process and upjet configures it with ps.Configuration.
func TerraformSetupBuilder(frameworkProvider fwprovider.Provider) terraform.SetupFn {
	return func(ctx context.Context, client client.Client, mg resource.Managed) (terraform.Setup, error) {
		ps := terraform.Setup{
			FrameworkProvider: frameworkProvider,
			Configuration:     map[string]any{},
		}

		pcSpec, namespacedProviderConfig, err := resolveProviderConfig(ctx, client, mg)
		if err != nil {
			return ps, errors.Wrap(err, "cannot resolve provider config")
		}

		if pcSpec.Host != "" {
			ps.Configuration["host"] = pcSpec.Host
		}

		// InjectedIdentity logs in with OIDC Auth as spec.identityID, with the
		// token of the provider pod, scoped to spec.organizationSlug if it is
		// set. No Secret is read.
		// resource.CommonCredentialExtractor does not handle this source.
		if pcSpec.Credentials.Source == xpv2.CredentialsSourceInjectedIdentity {
			if namespacedProviderConfig {
				return ps, errors.Errorf(errPodTokenNamespacedFmt, "credentials.source InjectedIdentity")
			}
			if pcSpec.IdentityID == nil || *pcSpec.IdentityID == "" {
				return ps, errors.New(errNoIdentityID)
			}
			oidcConfiguration, err := oidcAuthConfiguration(*pcSpec.IdentityID)
			if err != nil {
				return ps, err
			}
			auth := map[string]any{
				"oidc": oidcConfiguration,
			}
			if pcSpec.OrganizationSlug != nil && *pcSpec.OrganizationSlug != "" {
				auth["organization_slug"] = *pcSpec.OrganizationSlug
			}
			ps.Configuration["auth"] = auth
			return ps, nil
		}

		data, err := resource.CommonCredentialExtractor(ctx, pcSpec.Credentials.Source, client, pcSpec.Credentials.CommonCredentialSelectors)
		if err != nil {
			return ps, errors.Wrap(err, errExtractCredentials)
		}

		creds := map[string]any{}
		if err := json.Unmarshal(data, &creds); err != nil {
			return ps, errors.Wrap(err, errUnmarshalCredentials)
		}

		authField, ok := creds["auth"]
		if !ok || authField == nil {
			return ps, errors.Wrap(fmt.Errorf("auth is not set"), errUnmarshalCredentials)
		}

		authMap, ok := authField.(map[string]any)
		if !ok {
			return ps, errors.Wrap(fmt.Errorf("auth is not a valid object"), errUnmarshalCredentials)
		}

		// OIDC Auth and Kubernetes Auth send a token of the provider pod to
		// spec.host and log in as any identity that trusts it. Only cluster
		// scoped ProviderConfigs, which need a cluster wide permission to
		// create, may use them.
		if namespacedProviderConfig {
			for _, podTokenMethod := range []string{"oidc", "kubernetes"} {
				if method, ok := authMap[podTokenMethod]; ok && method != nil {
					return ps, errors.Errorf(errPodTokenNamespacedFmt, podTokenMethod+" auth")
				}
			}
		}

		if universal, ok := authMap["universal"]; ok && universal != nil {
			universalMap, ok := universal.(map[string]any)
			if !ok {
				return ps, errors.Wrap(fmt.Errorf("universal auth is not a valid object"), errUnmarshalCredentials)
			}

			clientID, hasClientID := universalMap["client_id"]
			clientSecret, hasClientSecret := universalMap["client_secret"]

			if !hasClientID || !hasClientSecret {
				return ps, errors.Wrap(fmt.Errorf("missing client_id or client_secret in universal auth"), errUnmarshalCredentials)
			}

			ps.Configuration["auth"] = map[string]any{
				"universal": map[string]any{
					"client_id":     clientID,
					"client_secret": clientSecret,
				},
			}
		}

		if token, ok := authMap["token"]; ok && token != nil {
			ps.Configuration["auth"] = map[string]any{
				"token": token,
			}
		}

		if kubernetes, ok := authMap["kubernetes"]; ok && kubernetes != nil {
			kubernetesMap, ok := kubernetes.(map[string]any)
			if !ok {
				return ps, errors.Wrap(fmt.Errorf("kubernetes auth is not a valid object"), errUnmarshalCredentials)
			}

			identityID, hasIdentityID := kubernetesMap["identity_id"]
			if !hasIdentityID {
				return ps, errors.Wrap(fmt.Errorf("missing identity_id in kubernetes auth"), errUnmarshalCredentials)
			}

			kubeMap := map[string]any{
				"identity_id": identityID,
			}

			serviceAccountTokenPath, hasServiceAccountTokenPath := kubernetesMap["service_account_token_path"]
			if hasServiceAccountTokenPath {
				kubeMap["service_account_token_path"] = serviceAccountTokenPath
			}

			ps.Configuration["auth"] = map[string]any{
				"kubernetes": kubeMap,
			}
		}

		if oidc, ok := authMap["oidc"]; ok && oidc != nil {
			identityID, err := oidcIdentityID(oidc)
			if err != nil {
				return ps, errors.Wrap(err, errUnmarshalCredentials)
			}
			oidcConfiguration, err := oidcAuthConfiguration(identityID)
			if err != nil {
				return ps, err
			}
			ps.Configuration["auth"] = map[string]any{
				"oidc": oidcConfiguration,
			}
		}

		if err := addOrganizationSlug(ps.Configuration, authMap); err != nil {
			return ps, errors.Wrap(err, errUnmarshalCredentials)
		}

		return ps, nil
	}
}

// addOrganizationSlug passes auth.organization_slug of the credentials to the
// Terraform provider, which then scopes the login to that organization, for
// example a sub-organization. A SubOrganizationGroup needs that: Infisical
// links the group into the organization of the session.
func addOrganizationSlug(configuration map[string]any, authMap map[string]any) error {
	slug, ok := authMap["organization_slug"]
	if !ok || slug == nil {
		return nil
	}
	slugString, ok := slug.(string)
	if !ok {
		return fmt.Errorf("organization_slug is not a string")
	}
	if slugString == "" {
		return nil
	}
	auth, ok := configuration["auth"].(map[string]any)
	if !ok {
		return fmt.Errorf("organization_slug is set, but no auth method is")
	}
	auth["organization_slug"] = slugString
	return nil
}

// oidcIdentityID returns the identity_id of the oidc object of the
// credentials Secret.
func oidcIdentityID(oidc any) (string, error) {
	oidcMap, ok := oidc.(map[string]any)
	if !ok {
		return "", fmt.Errorf("oidc auth is not a valid object")
	}
	identityID, hasIdentityID := oidcMap["identity_id"]
	if !hasIdentityID {
		return "", fmt.Errorf("missing identity_id in oidc auth")
	}
	identityIDString, ok := identityID.(string)
	if !ok || identityIDString == "" {
		return "", fmt.Errorf("identity_id in oidc auth is not a non-empty string")
	}
	return identityIDString, nil
}

// oidcAuthConfiguration reads the OIDC token file and exports the token for
// the Terraform provider, which runs in this process and reads it from the
// environment when upjet configures it right after this setup. The file is
// read on every reconcile because the kubelet rotates projected tokens. The
// path comes from the environment of the provider pod only, never from a
// ProviderConfig or a Secret.
func oidcAuthConfiguration(identityID string) (map[string]any, error) {
	tokenPath := os.Getenv(OIDCTokenPathEnvVar)
	if tokenPath == "" {
		tokenPath = DefaultOIDCTokenPath
	}
	tokenBytes, err := os.ReadFile(tokenPath) //nolint:gosec // the path is set by the provider operator, not a ProviderConfig or Secret
	if err != nil {
		return nil, fmt.Errorf("cannot read the OIDC token file: %w", err)
	}
	oidcToken := strings.TrimSpace(string(tokenBytes))
	if oidcToken == "" {
		return nil, fmt.Errorf("the OIDC token file %s is empty", tokenPath)
	}
	if err := os.Setenv(oidcTokenEnvVarName, oidcToken); err != nil {
		return nil, fmt.Errorf("cannot export the OIDC token: %w", err)
	}

	return map[string]any{
		"identity_id":                     identityID,
		"token_environment_variable_name": oidcTokenEnvVarName,
	}, nil
}

// resolveProviderConfig returns the spec of the ProviderConfig of the managed
// resource, and tracks its usage. Cluster scoped managed resources reference
// a cluster scoped ProviderConfig, namespaced managed resources reference a
// ProviderConfig in their namespace or a ClusterProviderConfig. The returned
// bool is true for a namespaced ProviderConfig, which a namespace user can
// create.
func resolveProviderConfig(ctx context.Context, crClient client.Client, mg resource.Managed) (*namespacedv1beta1.ProviderConfigSpec, bool, error) {
	switch managed := mg.(type) {
	case resource.LegacyManaged: //nolint:staticcheck // still handling cluster-scoped behavior
		pcSpec, err := resolveLegacy(ctx, crClient, managed)
		return pcSpec, false, err
	case resource.ModernManaged:
		return resolveModern(ctx, crClient, managed)
	default:
		return nil, false, errors.New("resource is not a managed resource")
	}
}

func resolveLegacy(ctx context.Context, crClient client.Client, mg resource.LegacyManaged) (*namespacedv1beta1.ProviderConfigSpec, error) { //nolint:staticcheck // still handling cluster-scoped behavior
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}
	pc := &clusterv1beta1.ProviderConfig{}
	if err := crClient.Get(ctx, types.NamespacedName{Name: configRef.Name}, pc); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	t := resource.NewLegacyProviderConfigUsageTracker(crClient, &clusterv1beta1.ProviderConfigUsage{})
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}

	return toSharedPCSpec(pc)
}

func resolveModern(ctx context.Context, crClient client.Client, mg resource.ModernManaged) (*namespacedv1beta1.ProviderConfigSpec, bool, error) {
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, false, errors.New(errNoProviderConfig)
	}

	pcRuntimeObj, err := crClient.Scheme().New(namespacedv1beta1.SchemeGroupVersion.WithKind(configRef.Kind))
	if err != nil {
		return nil, false, errors.Wrap(err, "unknown GVK for ProviderConfig")
	}
	pcObj, ok := pcRuntimeObj.(client.Object)
	if !ok {
		// This indicates a programming error, types are not properly generated
		return nil, false, errors.Errorf("%s is not an Object", configRef.Kind)
	}

	// a ProviderConfig is in the namespace of the managed resource, a
	// ClusterProviderConfig is cluster scoped
	key := types.NamespacedName{Name: configRef.Name}
	if configRef.Kind == namespacedv1beta1.ProviderConfigKind {
		key.Namespace = mg.GetNamespace()
	}
	if err := crClient.Get(ctx, key, pcObj); err != nil {
		return nil, false, errors.Wrap(err, errGetProviderConfig)
	}

	var pcSpec namespacedv1beta1.ProviderConfigSpec
	namespacedProviderConfig := false
	switch pc := pcObj.(type) {
	case *namespacedv1beta1.ProviderConfig:
		pcSpec = pc.Spec
		namespacedProviderConfig = true
		// a namespaced ProviderConfig can only use a Secret in its own namespace
		if pcSpec.Credentials.SecretRef != nil {
			pcSpec.Credentials.SecretRef.Namespace = mg.GetNamespace()
		}
	case *namespacedv1beta1.ClusterProviderConfig:
		pcSpec = pc.Spec
	default:
		return nil, false, errors.New("unknown provider config type")
	}
	t := resource.NewProviderConfigUsageTracker(crClient, &namespacedv1beta1.ProviderConfigUsage{})
	if err := t.Track(ctx, mg); err != nil {
		return nil, false, errors.Wrap(err, errTrackUsage)
	}
	return &pcSpec, namespacedProviderConfig, nil
}

// toSharedPCSpec converts the spec of a cluster scoped ProviderConfig to the
// spec of the namespaced one. Both have the same fields.
func toSharedPCSpec(pc *clusterv1beta1.ProviderConfig) (*namespacedv1beta1.ProviderConfigSpec, error) {
	data, err := json.Marshal(pc.Spec)
	if err != nil {
		return nil, err
	}

	var spec namespacedv1beta1.ProviderConfigSpec
	err = json.Unmarshal(data, &spec)
	return &spec, err
}
