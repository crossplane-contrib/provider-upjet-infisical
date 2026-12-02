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

The provider reads the JWT from `/var/run/secrets/infisical/token` on every reconcile, so a rotating token such as a projected service account token keeps working. The operator of the provider can change the path with the `INFISICAL_OIDC_TOKEN_PATH` environment variable of the provider pod; the credentials Secret cannot. To use a projected service account token, install the provider with a `DeploymentRuntimeConfig`:

```yaml
apiVersion: pkg.crossplane.io/v1beta1
kind: DeploymentRuntimeConfig
metadata:
  name: infisical-oidc
spec:
  serviceAccountTemplate:
    metadata:
      name: provider-infisical
  deploymentTemplate:
    spec:
      selector: {}
      template:
        spec:
          containers:
            - name: package-runtime
              volumeMounts:
                - name: infisical-token
                  mountPath: /var/run/secrets/infisical
                  readOnly: true
          volumes:
            - name: infisical-token
              projected:
                sources:
                  - serviceAccountToken:
                      path: token
                      audience: infisical
                      expirationSeconds: 3600
```

Reference it from the `Provider` with `spec.runtimeConfigRef.name: infisical-oidc`. In the OIDC Auth settings of the identity, set the OIDC Discovery URL and Issuer to the service account issuer of your cluster, the audience to `infisical`, and the subject to `system:serviceaccount:<provider namespace>:provider-infisical`.

All ProviderConfigs that use OIDC auth share the token of the provider pod, so any of them can log in as any identity that trusts that token.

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

The cluster scoped managed resources are in the `*.infisical.crossplane.io` API
groups, for example `project.infisical.crossplane.io/v1beta1`.

#### Managed resources

The provider has a managed resource for each of the 161 resources of the
Infisical Terraform provider 0.20.14. Every kind exists cluster scoped and namespaced.

| API group | Kinds |
|---|---|
| `appconnection.infisical.crossplane.io` | AppConnectionAws, AppConnectionAzureAppConfiguration, AppConnectionAzureClientSecrets, AppConnectionAzureDevops, AppConnectionAzureKeyVault, AppConnectionBitbucket, AppConnectionChef, AppConnectionCircleci, AppConnectionCloudflare, AppConnectionDatabricks, AppConnectionDatadog, AppConnectionDigicert, AppConnectionF5BigIp, AppConnectionFlyio, AppConnectionGcp, AppConnectionGithub, AppConnectionGitlab, AppConnectionHashicorpVault, AppConnectionKempLoadmaster, AppConnectionLdap, AppConnectionLitellm, AppConnectionMssql, AppConnectionMysql, AppConnectionNetscaler, AppConnectionNutanixPrismCentral, AppConnectionOnePassword, AppConnectionOracledb, AppConnectionPostgres, AppConnectionRender, AppConnectionSpacelift, AppConnectionSsh, AppConnectionSupabase, AppConnectionWinrm |
| `certificatesync.infisical.crossplane.io` | AwsCertificateManager, AwsElasticLoadBalancer, AwsSecretsManager, AzureKeyVault, Certificate, Chef, CloudflareCustomCertificate, F5BigIp, GcpCertificateManager, KempLoadmaster, LinuxServer, Netscaler, NutanixPrismCentral, WindowsServer |
| `certmanager.infisical.crossplane.io` | Application, ApplicationApprovalPolicy, ApplicationGroup, ApplicationIdentity, ApplicationProfile, ApplicationUser, CaCertificate, Certificate, CertificatePolicy, CertificateProfile, ExternalCaAcme, ExternalCaAdcs, ExternalCaDigicert, Group, Identity, InternalCa, User |
| `dynamicsecret.infisical.crossplane.io` | AwsIam, Kubernetes, MongoAtlas, MongoDb, SqlDatabase |
| `gateway.infisical.crossplane.io` | EnrollmentToken, Gateway |
| `group.infisical.crossplane.io` | Group, GroupMachineIdentity |
| `identity.infisical.crossplane.io` | AwsAuth, AzureAuth, GcpAuth, Identity, JwtAuth, KubernetesAuth, KubernetesAuthTemplate, OidcAuth, OidcAuthTemplate, TlsCertAuth, TokenAuth, TokenAuthToken, UniversalAuth, UniversalAuthClientSecret |
| `integration.infisical.crossplane.io` | AwsParameterStore, AwsSecretsManager, Circleci, Databricks, GcpSecretManager |
| `kms.infisical.crossplane.io` | ExternalAws, Key |
| `organization.infisical.crossplane.io` | Alert, Role, SubOrganization, SubOrganizationGroup |
| `pam.infisical.crossplane.io` | AccountGroup, AccountIdentity, AccountKubernetes, AccountPostgres, AccountSsh, AccountTemplate, AccountUser, AccountWindowsAd, Folder, FolderGroup, FolderIdentity, FolderUser, Group, Identity, User |
| `project.infisical.crossplane.io` | AccessApprovalPolicy, Project, ProjectEnvironment, ProjectGroup, ProjectIdentity, ProjectIdentitySpecificPrivilege, ProjectRole, ProjectScopedIdentity, ProjectTemplate, ProjectUser, SecretApprovalPolicy, Webhook |
| `secret.infisical.crossplane.io` | Secret, SecretFolder, SecretImport, SecretTag, SecretValidationRuleDynamicSecrets, SecretValidationRuleSecretRotations, SecretValidationRuleStaticSecrets |
| `secretrotation.infisical.crossplane.io` | SecretRotationAuth0ClientSecret, SecretRotationAwsIamUserSecret, SecretRotationAzureClientSecret, SecretRotationDatadogApiKey, SecretRotationGcpServiceAccountKey, SecretRotationLdapPassword, SecretRotationLitellmApiKey, SecretRotationMssqlCredentials, SecretRotationMysqlCredentials, SecretRotationOracledbCredentials, SecretRotationPostgresCredentials |
| `secretsync.infisical.crossplane.io` | SecretSyncAwsParameterStore, SecretSyncAwsSecretsManager, SecretSyncAzureAppConfiguration, SecretSyncAzureDevops, SecretSyncAzureKeyVault, SecretSyncBitbucket, SecretSyncCircleci, SecretSyncCloudflarePages, SecretSyncCloudflareWorkers, SecretSyncDatabricks, SecretSyncFlyio, SecretSyncGcpSecretManager, SecretSyncGithub, SecretSyncGitlab, SecretSyncOnePassword, SecretSyncRender, SecretSyncSpacelift, SecretSyncSupabase |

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

See `examples/namespaced/providerconfig/` for a `ClusterProviderConfig`.

The API reference is on
[doc.crds.dev](https://doc.crds.dev/github.com/crossplane-contrib/provider-upjet-infisical).

## Developing

See [DEVELOP.md](DEVELOP.md) to add a resource, update the Terraform
provider and cut a release, and [test/e2e/README.md](test/e2e/README.md) for
the end-to-end tests against a real Infisical organization.

## Report a Bug

For filing bugs, suggesting improvements, or requesting new features, please
open an [issue](https://github.com/crossplane-contrib/provider-upjet-infisical/issues).
