package organization

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures the resources of the organization group.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("infisical_alert", func(r *config.Resource) {
		r.Kind = "Alert"
		r.ShortGroup = "organization"
		r.References["project_id"] = config.Reference{TerraformName: "infisical_project"}
	})

	p.AddResourceConfigurator("infisical_org_role", func(r *config.Resource) {
		r.Kind = "Role"
		r.ShortGroup = "organization"
	})

	p.AddResourceConfigurator("infisical_sub_organization", func(r *config.Resource) {
		r.Kind = "SubOrganization"
		r.ShortGroup = "organization"
	})

	p.AddResourceConfigurator("infisical_sub_organization_group", func(r *config.Resource) {
		r.Kind = "SubOrganizationGroup"
		r.ShortGroup = "organization"
		r.References["group_id"] = config.Reference{TerraformName: "infisical_group"}
	})

	p.AddResourceConfigurator("infisical_email_domain", func(r *config.Resource) {
		r.Kind = "EmailDomain"
		r.ShortGroup = "organization"
	})

	p.AddResourceConfigurator("infisical_email_domain_verification", func(r *config.Resource) {
		r.Kind = "EmailDomainVerification"
		r.ShortGroup = "organization"
		r.References["email_domain_id"] = config.Reference{TerraformName: "infisical_email_domain"}
	})

	p.AddResourceConfigurator("infisical_sso_ldap", func(r *config.Resource) {
		r.Kind = "SsoLdap"
		r.ShortGroup = "organization"
	})

	p.AddResourceConfigurator("infisical_sso_ldap_group_map", func(r *config.Resource) {
		r.Kind = "SsoLdapGroupMap"
		r.ShortGroup = "organization"
		r.References["ldap_config_id"] = config.Reference{TerraformName: "infisical_sso_ldap"}
	})

	p.AddResourceConfigurator("infisical_sso_oidc", func(r *config.Resource) {
		r.Kind = "SsoOidc"
		r.ShortGroup = "organization"
	})

	p.AddResourceConfigurator("infisical_sso_saml", func(r *config.Resource) {
		r.Kind = "SsoSaml"
		r.ShortGroup = "organization"
	})

	p.AddResourceConfigurator("infisical_sso_settings", func(r *config.Resource) {
		r.Kind = "SsoSettings"
		r.ShortGroup = "organization"
	})
}
