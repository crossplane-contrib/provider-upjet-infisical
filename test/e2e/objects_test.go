//go:build e2e

/*
Copyright 2026 Infisical Inc.
*/

package e2e

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// object is one managed resource of the test fixtures in testdata. The
// fixtures are cluster scoped, and the test derives the namespaced object
// from the same fixture.
type object struct {
	// file is the name of the fixture file, without ".yaml".
	file string
	// name is the suffix of the Kubernetes name, after the set prefix.
	name string
	// shortGroup is the API group without the root group, for example
	// "project".
	shortGroup string
	kind       string

	// parent objects are created first and deleted last, because other
	// objects reference them.
	parent bool

	// dependency objects are created after the parents and deleted before
	// them, but are created before and deleted after the other objects,
	// which need them without referencing them: a client secret needs the
	// universal auth of its identity.
	dependency bool

	// paidPlan is the feature of a paid Infisical plan that the object needs.
	// "" means it works on the free plan. Objects that need a paid plan are
	// only tested when INFISICAL_E2E_PAID_PLAN is "true".
	paidPlan string

	// aws objects need the AWS settings, and are only tested when all of
	// them are set.
	aws bool

	// gateway objects connect through the gateway that the test runs in the
	// cluster, to the servers of test/e2e/servers.yaml. The gateway only
	// runs when one of them is tested.
	gateway bool

	// servers objects connect to a server on the EC2 instance that run.sh
	// starts for the run (ec2-servers.sh), and are only tested when
	// INFISICAL_E2E_SERVERS_HOST is set.
	servers bool

	// loadBalancer objects need the load balancer that run.sh creates for
	// the run, and are only tested when INFISICAL_E2E_AWS_LOAD_BALANCER_ARN
	// is set.
	loadBalancer bool

	// update is the update test: a merge patch of spec.forProvider, and the
	// value that status.atProvider must then have. Values are JSON with the
	// placeholders of the fixtures.
	update *update
}

type update struct {
	set   string
	check string
	want  string
}

// tier is the step in which an object is created and deleted.
type tier string

const (
	parentTier     tier = "parents"
	dependencyTier tier = "dependencies"
	childTier      tier = "children"
)

// tier returns the tier of the object.
func (o object) tier() tier {
	switch {
	case o.parent:
		return parentTier
	case o.dependency:
		return dependencyTier
	default:
		return childTier
	}
}

// testName returns the name of the object in test output.
func (o object) testName() string {
	switch o.file {
	case "identity-kubernetes":
		return "Identity(for-KubernetesAuth)"
	case "project-kms":
		return "Project(kms)"
	case "appconnectionaws-org":
		return "AppConnectionAws(organization)"
	case "pamaccounttemplate-postgres":
		return "AccountTemplate(postgres)"
	case "pamaccounttemplate-kubernetes":
		return "AccountTemplate(kubernetes)"
	case "pamaccounttemplate-awsiam":
		return "AccountTemplate(awsiam)"
	case "pamaccounttemplate-mongodb":
		return "AccountTemplate(mongodb)"
	case "certificatesynccertificate":
		return "CertificateSyncCertificate"
	}
	if o.shortGroup == organizationGroup && o.kind == "Role" {
		return "OrganizationRole"
	}
	if o.kind == "Group" || o.kind == "Identity" {
		switch o.shortGroup {
		case certManagerGroup:
			return "CertManager" + o.kind
		case pamGroup:
			return "Pam" + o.kind
		}
	}
	return o.kind
}

// The features of a paid Infisical plan that test objects need. The free plan
// has no groups, access or secret approval policies, project templates,
// machine identity auth templates, custom project or organization roles,
// sub-organizations, secret rotations, dynamic secrets or external KMS. It
// allows three environments per project, which a new project already has,
// and five machine identities, which the identities of the provider and of
// the other tests already use.
const (
	paidGroups           = "groups"
	paidEnvironmentLimit = "more than three environments per project"
	paidAccessApproval   = "access approval policies"
	paidSecretApproval   = "secret approval policies"
	paidProjectTemplates = "project templates"
	paidAuthTemplates    = "machine identity auth templates"
	paidCustomRoles      = "custom roles"
	paidSubOrganizations = "sub-organizations"
	paidIdentityLimit    = "more than five machine identities"
	paidSecretRotation   = "secret rotations"
	paidDynamicSecrets   = "dynamic secrets"
	paidExternalKMS      = "external KMS (Enterprise)"
	paidGateways         = "gateways (Enterprise)"
	paidSSO              = "SSO"
)

func updateOf(set, check, want string) *update {
	return &update{set: set, check: check, want: want}
}

const (
	projectGroup    = "project"
	identityGroup   = "identity"
	secretGroup     = "secret"
	groupGroup      = "group"
	secretSyncGroup = "secretsync"

	organizationGroup = "organization"
	kmsGroup          = "kms"
	gatewayGroup      = "gateway"

	appConnectionGroup  = "appconnection"
	secretRotationGroup = "secretrotation"
	dynamicSecretGroup  = "dynamicsecret"

	certManagerGroup     = "certmanager"
	pamGroup             = "pam"
	certificateSyncGroup = "certificatesync"
)

// objects are all test objects. test/e2e/README.md lists the kinds they cover
// and the kinds that are not tested.
var objects = []object{
	{
		file: "project", name: "project", shortGroup: projectGroup, kind: "Project", parent: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "identity", name: "identity", shortGroup: identityGroup, kind: "Identity", parent: true,
		update: updateOf(`{"role":"no-access"}`, "status.atProvider.role", `"no-access"`),
	},
	{
		file: "identity-kubernetes", name: "identity-kubernetes", shortGroup: identityGroup, kind: "Identity", parent: true,
	},
	{
		file: "group", name: "group", shortGroup: groupGroup, kind: "Group", parent: true, paidPlan: paidGroups,
		update: updateOf(`{"name":"__PREFIX__-__RUN_ID__-updated"}`, "status.atProvider.name", `"__PREFIX__-__RUN_ID__-updated"`),
	},
	{
		file: "projectenvironment", name: "environment", shortGroup: projectGroup, kind: "ProjectEnvironment", paidPlan: paidEnvironmentLimit,
		update: updateOf(`{"name":"e2e-updated"}`, "status.atProvider.name", `"e2e-updated"`),
	},
	{
		file: "secretfolder", name: "folder", shortGroup: secretGroup, kind: "SecretFolder",
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "universalauth", name: "universal-auth", shortGroup: identityGroup, kind: "UniversalAuth", dependency: true,
		update: updateOf(`{"accessTokenTtl":3600}`, "status.atProvider.accessTokenTtl", `3600`),
	},
	{
		file: "kubernetesauth", name: "kubernetes-auth", shortGroup: identityGroup, kind: "KubernetesAuth", gateway: true, paidPlan: paidGateways,
		update: updateOf(`{"accessTokenTtl":3600}`, "status.atProvider.accessTokenTtl", `3600`),
	},
	{
		file: "projectidentity", name: "project-identity", shortGroup: projectGroup, kind: "ProjectIdentity",
		update: updateOf(`{"roles":[{"roleSlug":"member"}]}`, "status.atProvider.roles", `[{"roleSlug":"member"}]`),
	},
	{
		file: "projectuser", name: "project-user", shortGroup: projectGroup, kind: "ProjectUser", dependency: true,
		update: updateOf(`{"roles":[{"roleSlug":"member"}]}`, "status.atProvider.roles", `[{"roleSlug":"member"}]`),
	},
	{
		file: "projectgroup", name: "project-group", shortGroup: projectGroup, kind: "ProjectGroup", paidPlan: paidGroups,
		update: updateOf(`{"roles":[{"roleSlug":"member"}]}`, "status.atProvider.roles", `[{"roleSlug":"member"}]`),
	},
	{
		file: "projectrole", name: "project-role", shortGroup: projectGroup, kind: "ProjectRole", paidPlan: paidCustomRoles,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "accessapprovalpolicy", name: "access-approval-policy", shortGroup: projectGroup, kind: "AccessApprovalPolicy", paidPlan: paidAccessApproval,
		update: updateOf(`{"enforcementLevel":"hard"}`, "status.atProvider.enforcementLevel", `"hard"`),
	},
	{
		file: "secretapprovalpolicy", name: "secret-approval-policy", shortGroup: projectGroup, kind: "SecretApprovalPolicy", paidPlan: paidSecretApproval,
		update: updateOf(`{"enforcementLevel":"hard"}`, "status.atProvider.enforcementLevel", `"hard"`),
	},
	{
		file: "projecttemplate", name: "project-template", shortGroup: projectGroup, kind: "ProjectTemplate", paidPlan: paidProjectTemplates,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: githubSecretSyncFile, name: "secret-sync-github", shortGroup: secretSyncGroup, kind: "SecretSyncGithub",
		update: updateOf(`{"syncOptions":{"keySchema":"E2E_UPDATED_{{secretKey}}"}}`, "status.atProvider.syncOptions.keySchema", `"E2E_UPDATED_{{secretKey}}"`),
	},
	{
		file: "project-kms", name: "project-kms", shortGroup: projectGroup, kind: "Project", parent: true,
	},
	{
		file: "gateway", name: "gateway", shortGroup: gatewayGroup, kind: "Gateway", parent: true,
		update: updateOf(`{"name":"__PREFIX__-__RUN_ID__-updated"}`, "status.atProvider.name", `"__PREFIX__-__RUN_ID__-updated"`),
	},
	{
		file: "awsauth", name: "aws-auth", shortGroup: identityGroup, kind: "AwsAuth",
		update: updateOf(`{"accessTokenTtl":3600}`, "status.atProvider.accessTokenTtl", `3600`),
	},
	{
		file: "azureauth", name: "azure-auth", shortGroup: identityGroup, kind: "AzureAuth",
		update: updateOf(`{"accessTokenTtl":3600}`, "status.atProvider.accessTokenTtl", `3600`),
	},
	{
		file: "gcpauth", name: "gcp-auth", shortGroup: identityGroup, kind: "GcpAuth",
		update: updateOf(`{"accessTokenTtl":3600}`, "status.atProvider.accessTokenTtl", `3600`),
	},
	{
		file: "jwtauth", name: "jwt-auth", shortGroup: identityGroup, kind: "JwtAuth",
		update: updateOf(`{"boundSubject":"repo:example/e2e:ref:refs/heads/updated"}`, "status.atProvider.boundSubject", `"repo:example/e2e:ref:refs/heads/updated"`),
	},
	{
		file: "oidcauth", name: "oidc-auth", shortGroup: identityGroup, kind: "OidcAuth",
		update: updateOf(`{"boundSubject":"repo:example/e2e:ref:refs/heads/updated"}`, "status.atProvider.boundSubject", `"repo:example/e2e:ref:refs/heads/updated"`),
	},
	{
		file: "tlscertauth", name: "tls-cert-auth", shortGroup: identityGroup, kind: "TlsCertAuth",
		update: updateOf(`{"allowedCommonNames":["e2e-updated"]}`, "status.atProvider.allowedCommonNames", `["e2e-updated"]`),
	},
	{
		file: "tokenauth", name: "token-auth", shortGroup: identityGroup, kind: "TokenAuth", dependency: true,
		update: updateOf(`{"accessTokenTtl":3600}`, "status.atProvider.accessTokenTtl", `3600`),
	},
	{
		file: "tokenauthtoken", name: "token-auth-token", shortGroup: identityGroup, kind: "TokenAuthToken",
		update: updateOf(`{"name":"e2e-token-updated"}`, "status.atProvider.name", `"e2e-token-updated"`),
	},
	{
		file: "universalauthclientsecret", name: "universal-auth-client-secret", shortGroup: identityGroup, kind: "UniversalAuthClientSecret",
	},
	{
		file: "kubernetesauthtemplate", name: "kubernetes-auth-template", shortGroup: identityGroup, kind: "KubernetesAuthTemplate", paidPlan: paidAuthTemplates,
		update: updateOf(`{"allowedAudience":"infisical-updated"}`, "status.atProvider.allowedAudience", `"infisical-updated"`),
	},
	{
		file: "oidcauthtemplate", name: "oidc-auth-template", shortGroup: identityGroup, kind: "OidcAuthTemplate", paidPlan: paidAuthTemplates,
		update: updateOf(`{"boundAudiences":["infisical-updated"]}`, "status.atProvider.boundAudiences", `["infisical-updated"]`),
	},
	{
		file: "groupmachineidentity", name: "group-machine-identity", shortGroup: groupGroup, kind: "GroupMachineIdentity", paidPlan: paidGroups,
	},
	{
		file: "projectscopedidentity", name: "project-scoped-identity", shortGroup: projectGroup, kind: "ProjectScopedIdentity", paidPlan: paidIdentityLimit,
		update: updateOf(`{"roles":[{"roleSlug":"member"}]}`, "status.atProvider.roles", `[{"roleSlug":"member"}]`),
	},
	{
		file: "webhook", name: "webhook", shortGroup: projectGroup, kind: "Webhook",
		update: updateOf(`{"isDisabled":true}`, "status.atProvider.isDisabled", `true`),
	},
	{
		file: "secretimport", name: "secret-import", shortGroup: secretGroup, kind: "SecretImport",
	},
	{
		file: "secrettag", name: "secret-tag", shortGroup: secretGroup, kind: "SecretTag",
		update: updateOf(`{"color":"#dc2626"}`, "status.atProvider.color", `"#dc2626"`),
	},
	{
		file: "secretvalidationrulestaticsecrets", name: "secret-validation-rule", shortGroup: secretGroup, kind: "SecretValidationRuleStaticSecrets",
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "secretvalidationruledynamicsecrets", name: "secret-validation-rule-dynamic-secrets", shortGroup: secretGroup, kind: "SecretValidationRuleDynamicSecrets",
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "secretvalidationrulesecretrotations", name: "secret-validation-rule-secret-rotations", shortGroup: secretGroup, kind: "SecretValidationRuleSecretRotations",
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "organizationrole", name: "organization-role", shortGroup: organizationGroup, kind: "Role", paidPlan: paidCustomRoles,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "suborganization", name: "sub-organization", shortGroup: organizationGroup, kind: "SubOrganization", dependency: true, paidPlan: paidSubOrganizations,
	},
	{
		file: "suborganizationgroup", name: "sub-organization-group", shortGroup: organizationGroup, kind: "SubOrganizationGroup", paidPlan: paidSubOrganizations,
		update: updateOf(`{"roles":[{"roleSlug":"admin"}]}`, "status.atProvider.roles", `[{"roleSlug":"admin"}]`),
	},
	{
		file: "kmskey", name: "kms-key", shortGroup: kmsGroup, kind: "Key",
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "gatewayenrollmenttoken", name: "gateway-enrollment-token", shortGroup: gatewayGroup, kind: "EnrollmentToken", parent: true,
	},
	{
		file: "appconnectionaws", name: "app-connection-aws", shortGroup: appConnectionGroup, kind: "AppConnectionAws", dependency: true, aws: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "secretsyncawsparameterstore", name: "secret-sync-aws-parameter-store", shortGroup: secretSyncGroup, kind: "SecretSyncAwsParameterStore", aws: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "secretsyncawssecretsmanager", name: "secret-sync-aws-secrets-manager", shortGroup: secretSyncGroup, kind: "SecretSyncAwsSecretsManager", aws: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "secretrotationawsiamusersecret", name: "secret-rotation-aws-iam-user-secret", shortGroup: secretRotationGroup, kind: "SecretRotationAwsIamUserSecret", aws: true, paidPlan: paidSecretRotation,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "dynamicsecretawsiam", name: "dynamic-secret-aws-iam", shortGroup: dynamicSecretGroup, kind: "AwsIam", aws: true, paidPlan: paidDynamicSecrets,
		update: updateOf(`{"defaultTtl":"2h"}`, "status.atProvider.defaultTtl", `"2h"`),
	},
	{
		file: "kmsexternalaws", name: "kms-external-aws", shortGroup: kmsGroup, kind: "ExternalAws", aws: true, paidPlan: paidExternalKMS,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "certmanagerapplication", name: "certmanager-application", shortGroup: certManagerGroup, kind: "Application", parent: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "certmanagercertificatepolicy", name: "certmanager-certificate-policy", shortGroup: certManagerGroup, kind: "CertificatePolicy", parent: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "certmanagerinternalca", name: "certmanager-internal-ca", shortGroup: certManagerGroup, kind: "InternalCa", parent: true,
		update: updateOf(`{"name":"__PREFIX__-__RUN_ID__-root-updated"}`, "status.atProvider.name", `"__PREFIX__-__RUN_ID__-root-updated"`),
	},
	{
		file: "certmanagercertificateprofile", name: "certmanager-certificate-profile", shortGroup: certManagerGroup, kind: "CertificateProfile", dependency: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "certmanagergroup", name: "certmanager-group", shortGroup: certManagerGroup, kind: "Group", dependency: true, paidPlan: paidGroups,
		update: updateOf(`{"role":"admin"}`, "status.atProvider.role", `"admin"`),
	},
	{
		file: "certmanageridentity", name: "certmanager-identity", shortGroup: certManagerGroup, kind: "Identity", dependency: true,
		update: updateOf(`{"role":"admin"}`, "status.atProvider.role", `"admin"`),
	},
	{
		file: "certmanagerapplicationprofile", name: "certmanager-application-profile", shortGroup: certManagerGroup, kind: "ApplicationProfile", dependency: true,
		update: updateOf(`{"apiConfig":{"renewBeforeDays":14}}`, "status.atProvider.apiConfig.renewBeforeDays", `14`),
	},
	{
		file: "certmanagerapplicationgroup", name: "certmanager-application-group", shortGroup: certManagerGroup, kind: "ApplicationGroup", paidPlan: paidGroups,
		update: updateOf(`{"role":"auditor"}`, "status.atProvider.role", `"auditor"`),
	},
	{
		file: "certmanagerapplicationidentity", name: "certmanager-application-identity", shortGroup: certManagerGroup, kind: "ApplicationIdentity",
		update: updateOf(`{"role":"auditor"}`, "status.atProvider.role", `"auditor"`),
	},
	{
		file: "certmanagerapplicationuser", name: "certmanager-application-user", shortGroup: certManagerGroup, kind: "ApplicationUser",
		update: updateOf(`{"role":"auditor"}`, "status.atProvider.role", `"auditor"`),
	},
	{
		file: "certmanagercertificate", name: "certmanager-certificate", shortGroup: certManagerGroup, kind: "Certificate", dependency: true,
	},
	{
		file: "certmanagercacertificate", name: "certmanager-ca-certificate", shortGroup: certManagerGroup, kind: "CaCertificate",
	},
	{
		file: "pamfolder", name: "pam-folder", shortGroup: pamGroup, kind: "Folder", parent: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "pamgroup", name: "pam-group", shortGroup: pamGroup, kind: "Group", dependency: true, paidPlan: paidGroups,
		update: updateOf(`{"role":"admin"}`, "status.atProvider.role", `"admin"`),
	},
	{
		file: "pamidentity", name: "pam-identity", shortGroup: pamGroup, kind: "Identity", dependency: true,
		update: updateOf(`{"role":"admin"}`, "status.atProvider.role", `"admin"`),
	},
	{
		file: "pamfoldergroup", name: "pam-folder-group", shortGroup: pamGroup, kind: "FolderGroup", paidPlan: paidGroups,
		update: updateOf(`{"role":"auditor"}`, "status.atProvider.role", `"auditor"`),
	},
	{
		file: "pamfolderidentity", name: "pam-folder-identity", shortGroup: pamGroup, kind: "FolderIdentity",
		update: updateOf(`{"role":"auditor"}`, "status.atProvider.role", `"auditor"`),
	},
	{
		file: "pamfolderuser", name: "pam-folder-user", shortGroup: pamGroup, kind: "FolderUser", dependency: true,
		update: updateOf(`{"role":"auditor"}`, "status.atProvider.role", `"auditor"`),
	},
	{
		file: "pamaccounttemplate", name: "pam-account-template", shortGroup: pamGroup, kind: "AccountTemplate",
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "pamaccounttemplate-postgres", name: "pam-account-template-postgres", shortGroup: pamGroup, kind: "AccountTemplate", dependency: true, gateway: true, paidPlan: paidGateways,
	},
	{
		file: "pamaccountpostgres", name: "pam-account-postgres", shortGroup: pamGroup, kind: "AccountPostgres", dependency: true, gateway: true, paidPlan: paidGateways,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "pamaccountgroup", name: "pam-account-group", shortGroup: pamGroup, kind: "AccountGroup", paidPlan: paidGroups,
		update: updateOf(`{"role":"auditor"}`, "status.atProvider.role", `"auditor"`),
	},
	{
		file: "pamaccountidentity", name: "pam-account-identity", shortGroup: pamGroup, kind: "AccountIdentity", paidPlan: paidGateways,
		update: updateOf(`{"role":"auditor"}`, "status.atProvider.role", `"auditor"`),
	},
	{
		file: "pamaccountuser", name: "pam-account-user", shortGroup: pamGroup, kind: "AccountUser", paidPlan: paidGateways,
		update: updateOf(`{"role":"auditor"}`, "status.atProvider.role", `"auditor"`),
	},
	{
		file: "dynamicsecretsqldatabase", name: "dynamic-secret-sql-database", shortGroup: dynamicSecretGroup, kind: "SqlDatabase", gateway: true, paidPlan: paidGateways,
		update: updateOf(`{"defaultTtl":"2h"}`, "status.atProvider.defaultTtl", `"2h"`),
	},
	{
		file: "pamaccountssh", name: "pam-account-ssh", shortGroup: pamGroup, kind: "AccountSsh", gateway: true, paidPlan: paidGateways,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "pamaccounttemplate-kubernetes", name: "pam-account-template-kubernetes", shortGroup: pamGroup, kind: "AccountTemplate", gateway: true, paidPlan: paidGateways,
	},
	{
		file: "pamaccountkubernetes", name: "pam-account-kubernetes", shortGroup: pamGroup, kind: "AccountKubernetes", gateway: true, paidPlan: paidGateways,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "appconnectionssh", name: "app-connection-ssh", shortGroup: appConnectionGroup, kind: "AppConnectionSsh", dependency: true, gateway: true, paidPlan: paidGateways,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "appconnectionhashicorpvault", name: "app-connection-hashicorp-vault", shortGroup: appConnectionGroup, kind: "AppConnectionHashicorpVault", gateway: true, paidPlan: paidGateways,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "dynamicsecretkubernetes", name: "dynamic-secret-kubernetes", shortGroup: dynamicSecretGroup, kind: "Kubernetes", gateway: true, paidPlan: paidGateways,
		update: updateOf(`{"defaultTtl":"2h"}`, "status.atProvider.defaultTtl", `"2h"`),
	},
	{
		file: "certificatesynclinuxserver", name: "certificate-sync-linux-server", shortGroup: certificateSyncGroup, kind: "LinuxServer", gateway: true, paidPlan: paidGateways,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "groupuser", name: "group-user", shortGroup: groupGroup, kind: "GroupUser", paidPlan: paidGroups,
	},
	{
		file: "emaildomain", name: "email-domain", shortGroup: organizationGroup, kind: "EmailDomain",
	},
	{
		// The approver is the FolderUser, a dependency.
		file: "pamfolderapprovalpolicy", name: "pam-folder-approval-policy", shortGroup: pamGroup, kind: "FolderApprovalPolicy",
		update: updateOf(`{"constraints":{"accessDuration":{"max":"2d"}}}`, "status.atProvider.constraints.accessDuration.max", `"2d"`),
	},
	{
		file: "pamaccounttemplate-mongodb", name: "pam-account-template-mongodb", shortGroup: pamGroup, kind: "AccountTemplate", dependency: true, gateway: true, paidPlan: paidGateways,
	},
	{
		file: "pamaccountmongodb", name: "pam-account-mongodb", shortGroup: pamGroup, kind: "AccountMongodb", gateway: true, paidPlan: paidGateways,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "appconnectionpostgres", name: "app-connection-postgres", shortGroup: appConnectionGroup, kind: "AppConnectionPostgres", dependency: true, servers: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "appconnectionmysql", name: "app-connection-mysql", shortGroup: appConnectionGroup, kind: "AppConnectionMysql", dependency: true, servers: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "appconnectionmssql", name: "app-connection-mssql", shortGroup: appConnectionGroup, kind: "AppConnectionMssql", dependency: true, servers: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "appconnectionoracledb", name: "app-connection-oracledb", shortGroup: appConnectionGroup, kind: "AppConnectionOracledb", dependency: true, servers: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "appconnectionldap", name: "app-connection-ldap", shortGroup: appConnectionGroup, kind: "AppConnectionLdap", dependency: true, servers: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "appconnectionlitellm", name: "app-connection-litellm", shortGroup: appConnectionGroup, kind: "AppConnectionLitellm", dependency: true, servers: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "secretrotationpostgrescredentials", name: "secret-rotation-postgres-credentials", shortGroup: secretRotationGroup, kind: "SecretRotationPostgresCredentials", servers: true, paidPlan: paidSecretRotation,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "secretrotationmysqlcredentials", name: "secret-rotation-mysql-credentials", shortGroup: secretRotationGroup, kind: "SecretRotationMysqlCredentials", servers: true, paidPlan: paidSecretRotation,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "secretrotationmssqlcredentials", name: "secret-rotation-mssql-credentials", shortGroup: secretRotationGroup, kind: "SecretRotationMssqlCredentials", servers: true, paidPlan: paidSecretRotation,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "secretrotationoracledbcredentials", name: "secret-rotation-oracledb-credentials", shortGroup: secretRotationGroup, kind: "SecretRotationOracledbCredentials", servers: true, paidPlan: paidSecretRotation,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "secretrotationldappassword", name: "secret-rotation-ldap-password", shortGroup: secretRotationGroup, kind: "SecretRotationLdapPassword", servers: true, paidPlan: paidSecretRotation,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "secretrotationlitellmapikey", name: "secret-rotation-litellm-api-key", shortGroup: secretRotationGroup, kind: "SecretRotationLitellmApiKey", servers: true, paidPlan: paidSecretRotation,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "dynamicsecretmongodb", name: "dynamic-secret-mongo-db", shortGroup: dynamicSecretGroup, kind: "MongoDb", servers: true, paidPlan: paidDynamicSecrets,
		update: updateOf(`{"defaultTtl":"2h"}`, "status.atProvider.defaultTtl", `"2h"`),
	},
	{
		file: "certmanagerapplicationapprovalpolicy", name: "certmanager-application-approval-policy", shortGroup: certManagerGroup, kind: "ApplicationApprovalPolicy",
		update: updateOf(`{"maxRequestTtl":"3d"}`, "status.atProvider.maxRequestTtl", `"3d"`),
	},
	{
		file: "alert", name: "alert", shortGroup: organizationGroup, kind: "Alert",
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "appconnectionaws-org", name: "app-connection-aws-org", shortGroup: appConnectionGroup, kind: "AppConnectionAws", dependency: true, aws: true,
	},
	{
		file: "certificatesyncawscertificatemanager", name: "certificate-sync-aws-certificate-manager", shortGroup: certificateSyncGroup, kind: "AwsCertificateManager", dependency: true, aws: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "certificatesyncawssecretsmanager", name: "certificate-sync-aws-secrets-manager", shortGroup: certificateSyncGroup, kind: "AwsSecretsManager", aws: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "certificatesynccertificate", name: "certificate-sync-certificate", shortGroup: certificateSyncGroup, kind: "Certificate", aws: true,
	},
	{
		file: "certificatesyncawselasticloadbalancer", name: "certificate-sync-aws-elastic-load-balancer", shortGroup: certificateSyncGroup, kind: "AwsElasticLoadBalancer", aws: true, loadBalancer: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "pamaccounttemplate-awsiam", name: "pam-account-template-awsiam", shortGroup: pamGroup, kind: "AccountTemplate", dependency: true, aws: true,
	},
	{
		file: "pamaccountawsiam", name: "pam-account-awsiam", shortGroup: pamGroup, kind: "AccountAwsIam", aws: true,
		update: updateOf(`{"description":"updated by e2e"}`, "status.atProvider.description", `"updated by e2e"`),
	},
	{
		file: "secret", name: "secret", shortGroup: secretGroup, kind: "Secret",
		update: updateOf(`{"secretReminder":{"note":"updated by e2e"}}`, "status.atProvider.secretReminder.note", `"updated by e2e"`),
	},
}

// checkFixtures returns the problems with the fixture files: every object of
// objects and ssoObjects needs a fixture, whose first line is the Infisical
// plan it needs, as planLine returns it.
func checkFixtures() []string {
	var problems []string
	for _, o := range slices.Concat(objects, ssoObjects) {
		path := filepath.Join("testdata", o.file+".yaml")
		raw, err := os.ReadFile(path)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", path, err))
			continue
		}
		firstLine, _, _ := strings.Cut(string(raw), "\n")
		if want := o.planLine(); firstLine != want {
			problems = append(problems, fmt.Sprintf("%s: the first line is %q, want %q", path, firstLine, want))
		}
	}
	return problems
}

// planLine returns the first line of the fixture of the object, which says
// which Infisical plan the object needs.
func (o object) planLine() string {
	if o.paidPlan == "" {
		return "# Infisical plan: free"
	}
	return "# Infisical plan: paid (" + o.paidPlan + ")"
}

// ssoObjects are the kinds that exist once per organization. TestLifecycle
// would create them twice, once per scope, and runs in parallel would change
// the same settings: TestSSO tests them one after the other, in the cluster
// scope only, while run.sh holds the SSO lock.
var ssoObjects = []object{
	{
		file: "ssooidc", name: "sso-oidc", shortGroup: organizationGroup, kind: "SsoOidc", paidPlan: paidSSO,
		update: updateOf(`{"mfaClaimName":"e2e_amr"}`, "status.atProvider.mfaClaimName", `"e2e_amr"`),
	},
	{
		file: "ssosettings", name: "sso-settings", shortGroup: organizationGroup, kind: "SsoSettings", paidPlan: paidSSO,
		update: updateOf(`{"ssoMfaTrust":"signal"}`, "status.atProvider.ssoMfaTrust", `"signal"`),
	},
}

// githubSecretSyncFile is the fixture of the GitHub secret sync. Its test only
// runs when the optional GitHub settings are set.
const githubSecretSyncFile = "secretsyncgithub"

// pamAwsIamAccountFile is the fixture of the PAM AWS IAM account. Its test
// only runs when the role of test/e2e/aws-setup.sh is known.
const pamAwsIamAccountFile = "pamaccountawsiam"

// withoutObject returns the test objects without the object of the fixture
// file.
func withoutObject(all []object, file string) []object {
	kept := make([]object, 0, len(all))
	for _, o := range all {
		if o.file != file {
			kept = append(kept, o)
		}
	}
	return kept
}

// withoutPaidPlan returns the test objects that work on the free Infisical
// plan, and the test names of the objects that it leaves out.
func withoutPaidPlan(all []object) ([]object, []string) {
	kept := make([]object, 0, len(all))
	var skippedNames []string
	for _, o := range all {
		if o.paidPlan == "" {
			kept = append(kept, o)
			continue
		}
		skippedNames = append(skippedNames, fmt.Sprintf("%s (%s)", o.testName(), o.paidPlan))
	}
	return kept, skippedNames
}

// withoutObjects returns the objects without those that need something that
// is not there, and the test names of those.
func withoutObjects(all []object, needs func(object) bool) ([]object, []string) {
	kept := make([]object, 0, len(all))
	var skippedNames []string
	for _, o := range all {
		if !needs(o) {
			kept = append(kept, o)
			continue
		}
		skippedNames = append(skippedNames, o.testName())
	}
	return kept, skippedNames
}

// withoutAWS returns the test objects without those that need AWS, and the
// names of those objects.
func withoutAWS(all []object) ([]object, []string) {
	kept := make([]object, 0, len(all))
	var skippedNames []string
	for _, o := range all {
		if !o.aws {
			kept = append(kept, o)
			continue
		}
		skippedNames = append(skippedNames, o.testName())
	}
	return kept, skippedNames
}

// objectByFile returns the test object of the fixture file.
func objectByFile(file string) object {
	o, ok := findObject(file)
	if !ok {
		panic("unknown test object " + file)
	}
	return o
}

// findObject returns the test object of the fixture file, if it is tested.
func findObject(file string) (object, bool) {
	for _, o := range objects {
		if o.file == file {
			return o, true
		}
	}
	return object{}, false
}

// withoutGroups returns the test objects whose short API group is not one of
// groups.
func withoutGroups(all []object, groups []string) []object {
	kept := make([]object, 0, len(all))
	for _, o := range all {
		if !slices.Contains(groups, o.shortGroup) {
			kept = append(kept, o)
		}
	}
	return kept
}
