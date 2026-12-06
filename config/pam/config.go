package pam

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// Configure configures the PAM (privileged access management) resources.
// account_id has no reference because a PAM account can be any of the
// account kinds.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("infisical_pam_account_group", func(r *config.Resource) {
		r.Kind = "AccountGroup"
		r.ShortGroup = "pam"
		r.References["group_id"] = config.Reference{TerraformName: "infisical_group"}
	})

	p.AddResourceConfigurator("infisical_pam_account_identity", func(r *config.Resource) {
		r.Kind = "AccountIdentity"
		r.ShortGroup = "pam"
		r.References["identity_id"] = config.Reference{TerraformName: "infisical_identity"}
	})

	p.AddResourceConfigurator("infisical_pam_account_kubernetes", func(r *config.Resource) {
		r.Kind = "AccountKubernetes"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
		r.References["template_id"] = config.Reference{TerraformName: "infisical_pam_account_template"}
		r.References["gateway_id"] = config.Reference{TerraformName: "infisical_gateway"}
	})

	p.AddResourceConfigurator("infisical_pam_account_postgres", func(r *config.Resource) {
		r.Kind = "AccountPostgres"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
		r.References["template_id"] = config.Reference{TerraformName: "infisical_pam_account_template"}
		r.References["gateway_id"] = config.Reference{TerraformName: "infisical_gateway"}
	})

	p.AddResourceConfigurator("infisical_pam_account_ssh", func(r *config.Resource) {
		r.Kind = "AccountSsh"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
		r.References["template_id"] = config.Reference{TerraformName: "infisical_pam_account_template"}
		r.References["gateway_id"] = config.Reference{TerraformName: "infisical_gateway"}
	})

	p.AddResourceConfigurator("infisical_pam_account_template", func(r *config.Resource) {
		r.Kind = "AccountTemplate"
		r.ShortGroup = "pam"
		r.References["gateway_id"] = config.Reference{TerraformName: "infisical_gateway"}
	})

	p.AddResourceConfigurator("infisical_pam_account_user", func(r *config.Resource) {
		r.Kind = "AccountUser"
		r.ShortGroup = "pam"
	})

	p.AddResourceConfigurator("infisical_pam_account_windows_ad", func(r *config.Resource) {
		r.Kind = "AccountWindowsAd"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
		r.References["template_id"] = config.Reference{TerraformName: "infisical_pam_account_template"}
		r.References["gateway_id"] = config.Reference{TerraformName: "infisical_gateway"}
	})

	p.AddResourceConfigurator("infisical_pam_folder", func(r *config.Resource) {
		r.Kind = "Folder"
		r.ShortGroup = "pam"
	})

	p.AddResourceConfigurator("infisical_pam_folder_group", func(r *config.Resource) {
		r.Kind = "FolderGroup"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
		r.References["group_id"] = config.Reference{TerraformName: "infisical_group"}
	})

	p.AddResourceConfigurator("infisical_pam_folder_identity", func(r *config.Resource) {
		r.Kind = "FolderIdentity"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
		r.References["identity_id"] = config.Reference{TerraformName: "infisical_identity"}
	})

	p.AddResourceConfigurator("infisical_pam_folder_user", func(r *config.Resource) {
		r.Kind = "FolderUser"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
	})

	p.AddResourceConfigurator("infisical_pam_group", func(r *config.Resource) {
		r.Kind = "Group"
		r.ShortGroup = "pam"
		r.References["group_id"] = config.Reference{TerraformName: "infisical_group"}
	})

	p.AddResourceConfigurator("infisical_pam_identity", func(r *config.Resource) {
		r.Kind = "Identity"
		r.ShortGroup = "pam"
		r.References["identity_id"] = config.Reference{TerraformName: "infisical_identity"}
	})

	p.AddResourceConfigurator("infisical_pam_user", func(r *config.Resource) {
		r.Kind = "User"
		r.ShortGroup = "pam"
	})

	p.AddResourceConfigurator("infisical_pam_account_aws_iam", func(r *config.Resource) {
		r.Kind = "AccountAwsIam"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
		r.References["template_id"] = config.Reference{TerraformName: "infisical_pam_account_template"}
		r.References["gateway_id"] = config.Reference{TerraformName: "infisical_gateway"}
	})

	p.AddResourceConfigurator("infisical_pam_account_mongodb", func(r *config.Resource) {
		r.Kind = "AccountMongodb"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
		r.References["template_id"] = config.Reference{TerraformName: "infisical_pam_account_template"}
		r.References["gateway_id"] = config.Reference{TerraformName: "infisical_gateway"}
	})

	p.AddResourceConfigurator("infisical_pam_folder_approval_policy", func(r *config.Resource) {
		r.Kind = "FolderApprovalPolicy"
		r.ShortGroup = "pam"
		r.References["folder_id"] = config.Reference{TerraformName: "infisical_pam_folder"}
	})
}
