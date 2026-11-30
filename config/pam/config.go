package pam

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// Configure configures the PAM (privileged access management) resources.
// account_id has no reference because a PAM account can be any of the
// account kinds.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("infisical_pam_account_group", func(r *config.Resource) {
		r.Kind = "PamAccountGroup"
		r.ShortGroup = "pam"
		r.References["group_id"] = config.Reference{TerraformName: "infisical_group"}
	})

	p.AddResourceConfigurator("infisical_pam_account_identity", func(r *config.Resource) {
		r.Kind = "PamAccountIdentity"
		r.ShortGroup = "pam"
		r.References["identity_id"] = config.Reference{TerraformName: "infisical_identity"}
	})

	p.AddResourceConfigurator("infisical_pam_account_kubernetes", func(r *config.Resource) {
		r.Kind = "PamAccountKubernetes"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
		r.References["template_id"] = config.Reference{TerraformName: "infisical_pam_account_template"}
		r.References["gateway_id"] = config.Reference{TerraformName: "infisical_gateway"}
	})

	p.AddResourceConfigurator("infisical_pam_account_postgres", func(r *config.Resource) {
		r.Kind = "PamAccountPostgres"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
		r.References["template_id"] = config.Reference{TerraformName: "infisical_pam_account_template"}
		r.References["gateway_id"] = config.Reference{TerraformName: "infisical_gateway"}
	})

	p.AddResourceConfigurator("infisical_pam_account_ssh", func(r *config.Resource) {
		r.Kind = "PamAccountSsh"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
		r.References["template_id"] = config.Reference{TerraformName: "infisical_pam_account_template"}
		r.References["gateway_id"] = config.Reference{TerraformName: "infisical_gateway"}
	})

	p.AddResourceConfigurator("infisical_pam_account_template", func(r *config.Resource) {
		r.Kind = "PamAccountTemplate"
		r.ShortGroup = "pam"
		r.References["gateway_id"] = config.Reference{TerraformName: "infisical_gateway"}
	})

	p.AddResourceConfigurator("infisical_pam_account_user", func(r *config.Resource) {
		r.Kind = "PamAccountUser"
		r.ShortGroup = "pam"
	})

	p.AddResourceConfigurator("infisical_pam_account_windows_ad", func(r *config.Resource) {
		r.Kind = "PamAccountWindowsAd"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
		r.References["template_id"] = config.Reference{TerraformName: "infisical_pam_account_template"}
		r.References["gateway_id"] = config.Reference{TerraformName: "infisical_gateway"}
	})

	p.AddResourceConfigurator("infisical_pam_folder", func(r *config.Resource) {
		r.Kind = "PamFolder"
		r.ShortGroup = "pam"
	})

	p.AddResourceConfigurator("infisical_pam_folder_group", func(r *config.Resource) {
		r.Kind = "PamFolderGroup"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
		r.References["group_id"] = config.Reference{TerraformName: "infisical_group"}
	})

	p.AddResourceConfigurator("infisical_pam_folder_identity", func(r *config.Resource) {
		r.Kind = "PamFolderIdentity"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
		r.References["identity_id"] = config.Reference{TerraformName: "infisical_identity"}
	})

	p.AddResourceConfigurator("infisical_pam_folder_user", func(r *config.Resource) {
		r.Kind = "PamFolderUser"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
	})

	p.AddResourceConfigurator("infisical_pam_group", func(r *config.Resource) {
		r.Kind = "PamGroup"
		r.ShortGroup = "pam"
		r.References["group_id"] = config.Reference{TerraformName: "infisical_group"}
	})

	p.AddResourceConfigurator("infisical_pam_identity", func(r *config.Resource) {
		r.Kind = "PamIdentity"
		r.ShortGroup = "pam"
		r.References["identity_id"] = config.Reference{TerraformName: "infisical_identity"}
	})

	p.AddResourceConfigurator("infisical_pam_user", func(r *config.Resource) {
		r.Kind = "PamUser"
		r.ShortGroup = "pam"
	})
}
