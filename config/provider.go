/*
Copyright 2021 Upbound Inc.
*/

package config

import (
	// Note(turkenh): we are importing this to embed provider schema document
	_ "embed"

	"github.com/humoflife/terraform-provider-infisical/xpprovider"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"

	"github.com/crossplane-contrib/provider-upjet-infisical/config/appconnection"
	"github.com/crossplane-contrib/provider-upjet-infisical/config/certificatesync"
	"github.com/crossplane-contrib/provider-upjet-infisical/config/certmanager"
	"github.com/crossplane-contrib/provider-upjet-infisical/config/dynamicsecret"
	"github.com/crossplane-contrib/provider-upjet-infisical/config/gateway"
	"github.com/crossplane-contrib/provider-upjet-infisical/config/group"
	"github.com/crossplane-contrib/provider-upjet-infisical/config/identity"
	"github.com/crossplane-contrib/provider-upjet-infisical/config/integration"
	"github.com/crossplane-contrib/provider-upjet-infisical/config/kms"
	"github.com/crossplane-contrib/provider-upjet-infisical/config/organization"
	"github.com/crossplane-contrib/provider-upjet-infisical/config/pam"
	"github.com/crossplane-contrib/provider-upjet-infisical/config/project"
	"github.com/crossplane-contrib/provider-upjet-infisical/config/secret"
	"github.com/crossplane-contrib/provider-upjet-infisical/config/secretrotation"
	"github.com/crossplane-contrib/provider-upjet-infisical/config/secretsync"
	"github.com/crossplane-contrib/provider-upjet-infisical/internal/version"
)

const (
	resourcePrefix = "infisical"
	modulePath     = "github.com/crossplane-contrib/provider-upjet-infisical"
)

//go:embed schema.json
var providerSchema string

//go:embed provider-metadata.yaml
var providerMetadata string

// GetProvider returns the configuration of the cluster scoped managed
// resources.
func GetProvider() *ujconfig.Provider {
	return newProvider("infisical.crossplane.io")
}

// GetProviderNamespaced returns the configuration of the namespaced managed
// resources.
func GetProviderNamespaced() *ujconfig.Provider {
	return newProvider("infisical.m.crossplane.io",
		ujconfig.WithExampleManifestConfiguration(ujconfig.ExampleManifestConfiguration{
			ManagedResourceNamespace: "default",
		}))
}

// newProvider returns the configuration of the managed resources in the given
// root group. All resources are reconciled with the Terraform Plugin Framework
// provider in-process (no-fork), so the provider does not run the Terraform CLI.
func newProvider(rootGroup string, opts ...ujconfig.ProviderOption) *ujconfig.Provider {
	opts = append([]ujconfig.ProviderOption{
		ujconfig.WithRootGroup(rootGroup),
		ujconfig.WithIncludeList([]string{}),
		ujconfig.WithTerraformPluginFrameworkIncludeList(ExternalNameConfigured()),
		ujconfig.WithTerraformPluginFrameworkProvider(xpprovider.New(version.TerraformProviderVersion)),
		ujconfig.WithFeaturesPackage("internal/features"),
		ujconfig.WithDefaultResourceOptions(
			ExternalNameConfigurations(),
			apiVersion,
		),
	}, opts...)
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata), opts...)

	for _, configure := range []func(provider *ujconfig.Provider){
		// add custom config functions
		project.Configure,
		identity.Configure,
		group.Configure,
		secretsync.Configure,
		secret.Configure,
		secretrotation.Configure,
		appconnection.Configure,
		certificatesync.Configure,
		certmanager.Configure,
		dynamicsecret.Configure,
		gateway.Configure,
		integration.Configure,
		kms.Configure,
		organization.Configure,
		pam.Configure,
	} {
		configure(pc)
	}

	pc.ConfigureResources()
	if err := normalizeExamples(pc); err != nil {
		panic(err)
	}
	return pc
}

// apiVersion sets the API version of every resource. All resources have the
// single version v1beta1, in both scopes.
func apiVersion(r *ujconfig.Resource) {
	r.Version = "v1beta1"
}
