# Provider Infisical

`provider-infisical` is a [Crossplane](https://crossplane.io/) provider
for [Infisical](https://infisical.com/). It is generated with
[Upjet](https://github.com/crossplane/upjet) from the
[Infisical Terraform provider](https://registry.terraform.io/providers/Infisical/infisical/latest/docs)
and exposes every Infisical Terraform resource as a Crossplane managed
resource, cluster scoped and namespaced. The Terraform provider runs
in-process, without a Terraform CLI.

This repository supersedes
[Infisical/provider-infisical](https://github.com/Infisical/provider-infisical)
(`xpkg.upbound.io/infisical-inc/provider-infisical`); see
[crossplane/org#131](https://github.com/crossplane/org/issues/131). To move
from that package, follow the [migration guide](docs/MIGRATION.md).

## Getting Started

Install the provider, after changing the version to the
[latest release](https://github.com/crossplane-contrib/provider-upjet-infisical/releases):

```yaml
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: provider-infisical
spec:
  package: xpkg.upbound.io/crossplane-contrib/provider-infisical:v0.1.0
```

The same package is also published to the Crossplane registry as
`xpkg.crossplane.io/crossplane-contrib/provider-infisical`. The package on the
[Upbound Marketplace](https://marketplace.upbound.io/providers/crossplane-contrib/provider-infisical)
is a copy of it.

### 🔐 Configuring Credentials

Before using the provider, create a Kubernetes `Secret` that contains your Infisical API credentials.
[docs/AUTHENTICATION.md](docs/AUTHENTICATION.md) compares the auth methods and
explains OIDC Auth in each deployment mode.

#### 1. Create a Secret

##### Authenticating with Universal Auth

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: example-creds
  namespace: crossplane-system
type: Opaque
stringData:
  # Placeholder IDs from Infisical documentation: https://github.com/Infisical/provider-infisical/blob/c9d8090ade3850a278028bd07ad6812fe0964776/README.md
  credentials: |
    {
      "auth": {
        "universal": {
          "client_id": "52eae513-7722-4bf0-af84-54cb1fa7d603",
          "client_secret": "672ae0e2a7b3ee97000d992ffc16726618cb3e4a43776978ca89f33e29ffdda0"
        }
      }
    }
```

##### Authenticating with Kubernetes Auth

This requires you to setup [Kubernetes Auth](https://infisical.com/docs/documentation/platform/identities/kubernetes-auth) with the controller's service account.

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: example-creds-1
  namespace: crossplane-system
type: Opaque
stringData:
  # Placeholder ID from Infisical documentation: https://github.com/Infisical/provider-infisical/blob/0080e9c647916aeceffe801733141f965e7ff5e1/README.md
  credentials: |
    {
      "auth": {
        "kubernetes": {
          "identity_id": "81310d3c-aa51-4299-93df-3a7f983aee1a"
        }
      }
    }
```

##### Authenticating with OIDC Auth

This requires you to setup [OIDC Auth](https://infisical.com/docs/documentation/platform/identities/oidc-auth/general) for a machine identity. Infisical fetches the signing keys of the token issuer through OIDC Discovery, so the discovery URL must be reachable from Infisical.

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: example-creds-1
  namespace: crossplane-system
type: Opaque
stringData:
  # Placeholder ID from Infisical documentation: https://github.com/Infisical/provider-infisical/blob/0080e9c647916aeceffe801733141f965e7ff5e1/README.md
  credentials: |
    {
      "auth": {
        "oidc": {
          "identity_id": "81310d3c-aa51-4299-93df-3a7f983aee1a"
        }
      }
    }
```

The provider reads the token from a file in its pod on every reconcile. Where
the token comes from depends on where Crossplane runs: on Upbound Cloud,
Upbound injects one into every provider pod; on a cluster you run yourself, a
projected service account token works. Use the `ProviderConfig` of the next
step, with this Secret, or skip the Secret with `credentials.source:
InjectedIdentity` and `spec.identityID`. OIDC Auth works only with a cluster
scoped `ProviderConfig` or a `ClusterProviderConfig`. See
[docs/AUTHENTICATION.md](docs/AUTHENTICATION.md) for a diagram of the login,
the `DeploymentRuntimeConfig` of each deployment mode, and the OIDC Auth
settings of the identity.

##### Authenticating with Token Auth

This requires you to setup [Token Auth](https://infisical.com/docs/documentation/platform/identities/token-auth).

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: example-creds-1
  namespace: crossplane-system
type: Opaque
stringData:
  credentials: |
    {
      "auth": {
        "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXV..."
      }
    }
```

#### 2. Create a ProviderConfig

```yaml
apiVersion: infisical.crossplane.io/v1beta1
kind: ProviderConfig
metadata:
  name: default
spec:
  host: https://app.infisical.com
  credentials:
    source: Secret
    secretRef:
      namespace: crossplane-system
      name: example-creds
      key: credentials
```

Now you can use `providerConfigRef.name: default` in your managed resources.

##### Log in to another organization

A login is scoped to the organization the machine identity was created in. To
log in to another organization the identity has access to, such as a
sub-organization, add `organization_slug` to the `auth` object of the Secret:

```json
{"auth":{"organization_slug":"my-sub-org","universal":{"client_id":"…","client_secret":"…"}}}
```

With `credentials.source: InjectedIdentity`, which has no Secret, set
`spec.organizationSlug` on the `ProviderConfig` instead. Use one
`ProviderConfig` per organization; a `SubOrganizationGroup` needs one scoped
to its sub-organization. Both fields are new after v0.1.3. See
[docs/AUTHENTICATION.md](docs/AUTHENTICATION.md#organization).

The cluster scoped managed resources are in the `*.infisical.crossplane.io` API
groups, for example `project.infisical.crossplane.io/v1beta1`.

#### Managed resources

The provider has 173 managed resources, one for each resource of the
Infisical Terraform provider 0.20.31 except the native integrations
(`infisical_integration_*`) and `infisical_project_identity_specific_privilege`,
which Infisical no longer creates. Every kind exists cluster scoped and namespaced.

| API group | Kinds |
|---|---|
| `appconnection.infisical.crossplane.io` | AppConnectionAdcs, AppConnectionAws, AppConnectionAzureAppConfiguration, AppConnectionAzureBlobStorage, AppConnectionAzureClientSecrets, AppConnectionAzureDevops, AppConnectionAzureKeyVault, AppConnectionBitbucket, AppConnectionChef, AppConnectionCircleci, AppConnectionCloudflare, AppConnectionDatabricks, AppConnectionDatadog, AppConnectionDigicert, AppConnectionF5BigIp, AppConnectionFlyio, AppConnectionGcp, AppConnectionGithub, AppConnectionGitlab, AppConnectionHashicorpVault, AppConnectionKempLoadmaster, AppConnectionLdap, AppConnectionLitellm, AppConnectionMssql, AppConnectionMysql, AppConnectionNetscaler, AppConnectionNutanixPrismCentral, AppConnectionOnePassword, AppConnectionOracledb, AppConnectionPaloAltoNetworks, AppConnectionPostgres, AppConnectionRender, AppConnectionSpacelift, AppConnectionSsh, AppConnectionSupabase, AppConnectionWinrm |
| `certificatesync.infisical.crossplane.io` | AwsCertificateManager, AwsElasticLoadBalancer, AwsSecretsManager, AzureKeyVault, Certificate, Chef, CloudflareCustomCertificate, F5BigIp, GcpCertificateManager, KempLoadmaster, LinuxServer, Netscaler, NutanixPrismCentral, PaloAltoNetworks, PaloAltoNetworksSslTlsProfile, WindowsServer |
| `certmanager.infisical.crossplane.io` | Application, ApplicationApprovalPolicy, ApplicationGroup, ApplicationIdentity, ApplicationProfile, ApplicationUser, CaCertificate, Certificate, CertificatePolicy, CertificateProfile, ExternalCaAcme, ExternalCaAdcs, ExternalCaDigicert, ExternalCaMicrosoftAdcs, Group, Identity, InternalCa, User |
| `dynamicsecret.infisical.crossplane.io` | AwsIam, Kubernetes, MongoAtlas, MongoDb, Openrouter, SqlDatabase |
| `gateway.infisical.crossplane.io` | EnrollmentToken, Gateway |
| `group.infisical.crossplane.io` | Group, GroupMachineIdentity, GroupUser |
| `identity.infisical.crossplane.io` | AwsAuth, AzureAuth, GcpAuth, Identity, JwtAuth, KubernetesAuth, KubernetesAuthTemplate, OidcAuth, OidcAuthTemplate, TlsCertAuth, TokenAuth, TokenAuthToken, UniversalAuth, UniversalAuthClientSecret |
| `kms.infisical.crossplane.io` | ExternalAws, Key |
| `organization.infisical.crossplane.io` | Alert, EmailDomain, EmailDomainVerification, Role, SsoLdap, SsoLdapGroupMap, SsoOidc, SsoSaml, SsoSettings, SubOrganization, SubOrganizationGroup |
| `pam.infisical.crossplane.io` | AccountAwsIam, AccountGroup, AccountIdentity, AccountKubernetes, AccountMongodb, AccountPostgres, AccountSsh, AccountTemplate, AccountUser, AccountWindowsAd, Folder, FolderApprovalPolicy, FolderGroup, FolderIdentity, FolderUser, Group, Identity, User |
| `project.infisical.crossplane.io` | AccessApprovalPolicy, Project, ProjectEnvironment, ProjectGroup, ProjectIdentity, ProjectRole, ProjectScopedIdentity, ProjectTemplate, ProjectUser, SecretApprovalPolicy, Webhook |
| `secret.infisical.crossplane.io` | Secret, SecretFolder, SecretImport, SecretTag, SecretValidationRuleDynamicSecrets, SecretValidationRuleSecretRotations, SecretValidationRuleStaticSecrets |
| `secretrotation.infisical.crossplane.io` | SecretRotationAuth0ClientSecret, SecretRotationAwsIamUserSecret, SecretRotationAzureClientSecret, SecretRotationDatadogApiKey, SecretRotationGcpServiceAccountKey, SecretRotationLdapPassword, SecretRotationLitellmApiKey, SecretRotationMssqlCredentials, SecretRotationMysqlCredentials, SecretRotationOracledbCredentials, SecretRotationPostgresCredentials |
| `secretsync.infisical.crossplane.io` | SecretSyncAwsParameterStore, SecretSyncAwsSecretsManager, SecretSyncAzureAppConfiguration, SecretSyncAzureDevops, SecretSyncAzureKeyVault, SecretSyncBitbucket, SecretSyncCircleci, SecretSyncCloudflarePages, SecretSyncCloudflareWorkers, SecretSyncDatabricks, SecretSyncFlyio, SecretSyncGcpSecretManager, SecretSyncGithub, SecretSyncGitlab, SecretSyncOnePassword, SecretSyncRender, SecretSyncSpacelift, SecretSyncSupabase |

`SsoSettings` exists once per organization. Creating one writes every
setting: a setting that the spec leaves out takes its default (`false`, or
`none` for `idpMfaTrust`), even if the organization had it on before.
Deleting it sets every setting back to its default
([source](https://github.com/humoflife/terraform-provider-infisical/blob/v0.20.31-xp.1/internal/provider/resource/sso_settings_resource.go)).

#### Namespaced managed resources

Every kind is also available as a namespaced managed resource in the
`*.infisical.m.crossplane.io` API groups, for example
`project.infisical.m.crossplane.io/v1beta1`. A namespaced managed resource
references a `ProviderConfig` in its own namespace, which reads the credentials
Secret from that namespace, or a cluster scoped `ClusterProviderConfig`. The
CRD requires `secretRef.namespace`, but a `ProviderConfig` always reads the
Secret from its own namespace:

```yaml
apiVersion: infisical.m.crossplane.io/v1beta1
kind: ProviderConfig
metadata:
  name: default
  namespace: team-a
spec:
  host: https://app.infisical.com
  credentials:
    source: Secret
    secretRef:
      name: example-creds
      namespace: team-a
      key: credentials
---
apiVersion: project.infisical.m.crossplane.io/v1beta1
kind: Project
metadata:
  name: example
  namespace: team-a
spec:
  forProvider:
    name: Example
    slug: example
    type: secret-manager
  providerConfigRef:
    kind: ProviderConfig
    name: default
```

See `examples/providerconfig/namespaced/v1beta1/` for a `ClusterProviderConfig`.

The API reference is on
[doc.crds.dev](https://doc.crds.dev/github.com/crossplane-contrib/provider-upjet-infisical).

## Developing

See [DEVELOP.md](DEVELOP.md) to add a resource, update the Terraform
provider and cut a release, and [test/e2e/README.md](test/e2e/README.md) for
the end-to-end tests against a real Infisical organization.

## Report a Bug

For filing bugs, suggesting improvements, or requesting new features, please
open an [issue](https://github.com/crossplane-contrib/provider-upjet-infisical/issues).
