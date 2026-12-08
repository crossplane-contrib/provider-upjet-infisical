# End-to-end tests

The e2e tests install the locally built provider into a kind cluster and run
the lifecycle (create, update, delete) of the kinds listed in
`objects_test.go` against a real Infisical instance, both as cluster scoped and
as namespaced managed resources (`TestLifecycle`). They run with Crossplane
1.20.15 and 2.5.0 in the **E2E Tests** workflow.

The update step is skipped for objects without an update test in
`objects_test.go`, so these kinds are only created and deleted:
`CaCertificate`, `Certificate`, `EmailDomain`, `EnrollmentToken`,
`GroupMachineIdentity`, `GroupUser`, `SecretImport`, `SubOrganization` and
`UniversalAuthClientSecret`. The second `Project` (a KMS project), `Identity`
(for `KubernetesAuth`), `AppConnectionAws` (of the organization) and
`AccountTemplate` (for PostgreSQL, Kubernetes and MongoDB) have no update test, but the first object of
each kind does. A run reports the skipped update steps, two per object
(cluster scoped and namespaced).

The tests cover 102 of the provider's 173 kinds. The other kinds are not tested
end to end; [UNTESTED.md](UNTESTED.md) lists them and why. To test another
kind, see [Add a test](#add-a-test).

The first line of every fixture in `testdata/` says which Infisical plan the
kind needs, `# Infisical plan: free` or `# Infisical plan: paid (<feature>)`.
The tests fail when that line does not match `paidPlan` in `objects_test.go`.
"Free" means that the test passed on an organization on the free plan, unless
the table says otherwise. "Paid" means that Infisical rejected the kind on the
free plan, with the feature in the error message.

| API group | Kind | Plan | Notes |
|---|---|---|---|
| `project` | `Project` (secret manager and KMS project) | free | |
| `project` | `ProjectEnvironment` | paid (more than three environments per project) | |
| `project` | `ProjectIdentity`, `ProjectUser` | free | |
| `project` | `ProjectGroup` | paid (groups) | |
| `project` | `ProjectRole` | paid (custom roles) | |
| `project` | `ProjectScopedIdentity` | paid (more than five machine identities) | |
| `project` | `AccessApprovalPolicy` | paid (access approval policies) | |
| `project` | `SecretApprovalPolicy` | paid (secret approval policies) | |
| `project` | `ProjectTemplate` | paid (project templates) | |
| `project` | `Webhook` | free | |
| `secret` | `SecretFolder`, `Secret`, `SecretImport`, `SecretTag`, `SecretValidationRuleStaticSecrets` | free | |
| `secret` | `SecretValidationRuleDynamicSecrets`, `SecretValidationRuleSecretRotations` | free (not verified) | Passed on the paid plan; not run on the free plan yet. |
| `identity` | `Identity` | free | |
| `identity` | `UniversalAuth`, `UniversalAuthClientSecret`, `TokenAuth`, `TokenAuthToken` | free | |
| `identity` | `AwsAuth`, `AzureAuth`, `GcpAuth`, `JwtAuth`, `OidcAuth`, `TlsCertAuth` | free | |
| `identity` | `KubernetesAuth` | paid (gateways (Enterprise)) | Reviews tokens with the Kubernetes API of the test cluster, through the gateway, see [Gateway](#gateway). |
| `identity` | `KubernetesAuthTemplate`, `OidcAuthTemplate` | paid (machine identity auth templates) | |
| `group` | `Group`, `GroupMachineIdentity` | paid (groups) | |
| `group` | `GroupUser` | paid (groups) | Adds the user of `INFISICAL_USER_EMAIL` to the test `Group`. |
| `organization` | `Role` | paid (custom roles) | |
| `organization` | `SubOrganization`, `SubOrganizationGroup` | paid (sub-organizations) | `SubOrganizationGroup` uses a ProviderConfig whose credentials set `auth.organization_slug` to the sub-organization. |
| `kms` | `Key` | free | |
| `gateway` | `Gateway`, `EnrollmentToken` | free | |
| `secretsync` | `SecretSyncGithub` | free (not verified) | Needs the GitHub settings, which the free plan run did not have. |
| `appconnection` | `AppConnectionAws` (of a project and of the organization) | free | Needs the AWS settings, see [AWS kinds](#aws-kinds). |
| `secretsync` | `SecretSyncAwsParameterStore`, `SecretSyncAwsSecretsManager` | free | Needs the AWS settings. |
| `secretrotation` | `SecretRotationAwsIamUserSecret` | paid (secret rotations) | Needs the AWS settings. |
| `dynamicsecret` | `AwsIam` | paid (dynamic secrets) | Needs the AWS settings. |
| `kms` | `ExternalAws` | paid (external KMS, Enterprise) | Needs the AWS settings. |
| `certmanager` | `Application`, `CertificatePolicy`, `CertificateProfile`, `InternalCa`, `CaCertificate`, `Certificate`, `ApplicationProfile` | free (not verified) | Needs the cert manager membership, see [Cert manager and PAM](#cert-manager-and-pam). |
| `certmanager` | `Identity`, `ApplicationIdentity`, `ApplicationUser` | free (not verified) | Needs the cert manager membership. |
| `certmanager` | `Group`, `ApplicationGroup` | paid (groups) | Needs the cert manager membership. |
| `certmanager` | `ApplicationApprovalPolicy` | free (not verified) | Needs the cert manager membership. The approver is the user of `INFISICAL_USER_EMAIL`. |
| `organization` | `EmailDomain` | free (not verified) | Claims a domain under `example.com`, which stays pending: nothing publishes its verification record. |
| `organization` | `Alert` | free (not verified) | A `cert-manager` alert, which needs the cert manager membership. |
| `certificatesync` | `AwsCertificateManager`, `AwsSecretsManager` | free (not verified) | Needs the AWS settings and the cert manager membership. Auto sync is off. `AwsSecretsManager` has no certificates and writes nothing to AWS. |
| `certificatesync` | `Certificate` | free | Adds the cert manager `Certificate` to the `AwsCertificateManager` sync, which can then write it to ACM. Needs the AWS settings and the cert manager membership. |
| `certificatesync` | `AwsElasticLoadBalancer` | free | Needs the AWS settings, the cert manager membership and the load balancer of the run, see [EC2 servers](#ec2-servers). |
| `pam` | `AccountAwsIam`, `AccountTemplate` (for AWS IAM) | free | Needs the AWS settings, the PAM membership and the IAM role `infisical-provider-e2e-pam`, see [AWS kinds](#aws-kinds). |
| `pam` | `Folder`, `Identity`, `FolderIdentity`, `FolderUser`, `AccountTemplate`, `FolderApprovalPolicy` | free (not verified) | Needs the PAM membership, see [Cert manager and PAM](#cert-manager-and-pam). |
| `pam` | `Group`, `FolderGroup` | paid (groups) | Needs the PAM membership. |
| `pam` | `AccountPostgres`, `AccountIdentity`, `AccountUser`, `AccountTemplate` (for PostgreSQL) | paid (gateways (Enterprise)) | Needs the PAM membership and a gateway, see [Gateway](#gateway). |
| `pam` | `AccountGroup` | paid (groups) | Needs the PAM membership and a gateway. |
| `dynamicsecret` | `SqlDatabase` | paid (gateways (Enterprise)) | A PostgreSQL dynamic secret. Needs a gateway. |
| `pam` | `AccountSsh`, `AccountKubernetes`, `AccountTemplate` (for Kubernetes) | paid (gateways (Enterprise)) | Needs the PAM membership and a gateway. |
| `pam` | `AccountMongodb`, `AccountTemplate` (for MongoDB) | paid (gateways (Enterprise)) | Needs the PAM membership and a gateway. |
| `appconnection` | `AppConnectionSsh`, `AppConnectionHashicorpVault` | paid (gateways (Enterprise)) | Needs a gateway. `AppConnectionSsh` is a connection of the organization. |
| `dynamicsecret` | `Kubernetes` | paid (gateways (Enterprise)) | Issues tokens of the service account of `servers.yaml`. Needs a gateway. |
| `certificatesync` | `LinuxServer` | paid (gateways (Enterprise)) | Uses `AppConnectionSsh`. Needs the cert manager membership and a gateway. It has no certificates and auto sync is off, so it writes nothing to the server. |
| `appconnection` | `AppConnectionPostgres`, `AppConnectionMysql`, `AppConnectionMssql`, `AppConnectionOracledb`, `AppConnectionLdap`, `AppConnectionLitellm` | free | Needs the EC2 servers, see [EC2 servers](#ec2-servers). |
| `secretrotation` | `SecretRotationPostgresCredentials`, `SecretRotationMysqlCredentials`, `SecretRotationMssqlCredentials`, `SecretRotationOracledbCredentials`, `SecretRotationLdapPassword`, `SecretRotationLitellmApiKey` | paid (secret rotations) | Needs the EC2 servers. |
| `dynamicsecret` | `MongoDb` | paid (dynamic secrets) | Needs the EC2 servers. |

### Known gaps

- `certmanager` `User` and `pam` `User` are not tested: they would add the
  user of `INFISICAL_USER_EMAIL` to the cert manager or PAM, and remove them
  when they are deleted, also when they were a member before the test.
- `pam` `AccountWindowsAd` is not tested: it needs an Active Directory
  domain controller, which cannot run in the kind cluster.
- The external CAs (`certmanager` `ExternalCaAcme`, `ExternalCaAdcs`,
  `ExternalCaDigicert`) are not tested: they need an account of the CA.

`run.sh` creates the kind cluster, installs Crossplane and the provider,
creates the ProviderConfigs, starts the servers of `servers.yaml`, runs the Go
tests in this folder, and then deletes everything it created, in Infisical
too. Every run has its own run ID, which is
part of the names of the Infisical resources, so runs in parallel do not
collide. If a resource cannot be deleted, the run prints a warning with the run
ID: delete the Infisical resources with that ID in their name by hand.

## Settings

| Environment variable | GitHub secret | Required | What it is |
|---|---|---|---|
| `INFISICAL_HOST` | `E2E_INFISICAL_HOST` | yes | URL of the Infisical instance, for example `https://app.infisical.com`. |
| `INFISICAL_CLIENT_ID` | `INFISICAL_CLIENT_ID` | yes | Client ID of a machine identity with Universal Auth. The provider authenticates with it. |
| `INFISICAL_CLIENT_SECRET` | `INFISICAL_CLIENT_SECRET` | yes | Client secret of that machine identity. |
| `INFISICAL_ORG_ID` | `INFISICAL_ORG_ID` | yes | ID of the organization in which the tests create machine identities. |
| `INFISICAL_USER_EMAIL` | `INFISICAL_USER_EMAIL` | yes | Email of an existing user of the organization. The tests add the user to a project and make them the approver of the approval policies. |
| `INFISICAL_GITHUB_CONNECTION_ID` | `INFISICAL_GITHUB_CONNECTION_ID` | no | ID of an existing GitHub App Connection in the organization. |
| `INFISICAL_GITHUB_REPO_OWNER` | `INFISICAL_GITHUB_REPO_OWNER` | no | Owner of the GitHub repository that the GitHub secret sync writes to. |
| `INFISICAL_GITHUB_REPO_NAME` | `INFISICAL_GITHUB_REPO_NAME` | no | Name of that repository. Use a repository for tests only: the sync writes secrets to it. |
| `INFISICAL_E2E_PAID_PLAN` | `INFISICAL_E2E_PAID_PLAN` | no | Set to `true` when the organization has a paid Infisical plan, to also test the kinds that need one. |
| `INFISICAL_OIDC_IDENTITY_ID` | `INFISICAL_OIDC_IDENTITY_ID` | no | ID of an identity whose OIDC auth trusts GitHub Actions OIDC tokens of this repository. Only used in GitHub Actions. |
| `INFISICAL_E2E_AWS_ACCESS_KEY_ID` | `INFISICAL_E2E_AWS_ACCESS_KEY_ID` | no | Access key ID of the IAM user of the AWS kinds, see [AWS kinds](#aws-kinds). |
| `INFISICAL_E2E_AWS_SECRET_ACCESS_KEY` | `INFISICAL_E2E_AWS_SECRET_ACCESS_KEY` | no | Secret access key of that user. |
| `INFISICAL_E2E_AWS_REGION` | `INFISICAL_E2E_AWS_REGION` | no | AWS region of the AWS resources, for example `us-east-1`. |
| `INFISICAL_E2E_AWS_KMS_KEY_ID` | `INFISICAL_E2E_AWS_KMS_KEY_ID` | no | ID of the KMS key of the external KMS. |

The tests create and delete the objects in `objects_test.go`, such as
projects, secrets, machine identities and their auth methods, groups, roles,
memberships, approval policies, webhooks, KMS keys, gateways,
sub-organizations, app connections, secret syncs, secret rotations, dynamic
secrets and external KMS, so the machine identity needs permission to manage these in
the organization.

The three GitHub settings are optional. Unless all three are set, the
`SecretSyncGithub` test does not run, and the run prints a warning. The other
tests run as usual.

Some kinds need a paid Infisical plan, see the table above. Unless
`INFISICAL_E2E_PAID_PLAN` is `true`, the tests of the kinds marked paid do not
run, and the run prints a warning. To see what the plan of an organization
allows, call `GET /api/v1/organizations/<org ID>/plan`.

For local runs, `E2E_SKIP_GROUPS` is a comma separated list of short API
groups, such as `kms,secretsync`, whose tests do not run. Only skip groups
whose objects no other test object needs: skipping `project` or `identity`
breaks the run, because most objects reference a project or an identity, and
skipping `gateway` needs `pam` and `dynamicsecret` skipped too.

The workflow takes the settings from the repository secrets in the last
column. Note that the host comes from the secret `E2E_INFISICAL_HOST`.

The four AWS settings are optional. Unless all of them are set, the tests of
the AWS kinds do not run, and the run prints a warning.

## Cert manager and PAM

The `certmanager` and `pam` kinds need the machine identity of the tests to
be a member of the Certificate Manager and of the PAM of the organization,
which it cannot add itself to: an administrator of each has to add it in
Infisical. For an organization where the identity is not a member, set
`E2E_SKIP_GROUPS=certmanager,certificatesync,organization,pam` for local runs
(`organization` because of the `cert-manager` `Alert`). Skipping `organization`
also skips the `organization` `Role`, `SubOrganization` and
`SubOrganizationGroup` tests.

`ApplicationUser` and `FolderUser` give the user of `INFISICAL_USER_EMAIL` a
role on the test application and folder, so that user must be a member of
the Certificate Manager and of the PAM.

## Gateway

Some kinds connect to a server through an Infisical gateway, which Infisical
reaches through one of its relays. `run.sh` starts the servers of
`servers.yaml` in the namespace `e2e-servers`: a PostgreSQL server, a MongoDB
server, an SSH server, a Vault server in dev mode, and a service account whose token
Infisical uses for the Kubernetes API of the test cluster
(`https://kubernetes.default.svc`). The passwords of the servers are random
for each run: `run.sh` writes them to the Secret `server-credentials`, which
the servers and the tests read. When the `Gateway` and its
`EnrollmentToken` exist, each scope starts a gateway in the same namespace,
with the token from the connection Secret of its `EnrollmentToken`, and waits
until the gateway logs that Infisical reached it (`gateway_test.go`). The objects marked `gateway` in `objects_test.go` then
connect through it to the servers, by their Service names. The gateways run
until `run.sh` deletes the cluster. A failed run saves the logs of the servers
and the gateways in `servers.log`, with the other diagnostics.

The gateway only needs outbound connections: TCP 443 to `INFISICAL_HOST` and
TCP 2222 to the relays of Infisical. Gateways need the Enterprise plan, so
these kinds are marked paid.

## AWS kinds

The tests of the AWS kinds give Infisical the access key of an IAM user,
which it uses to write to AWS. They need these AWS resources, which
`aws-setup.sh` creates and prints the settings for:

| AWS resource | Used by |
|---|---|
| IAM user `infisical-provider-e2e` with an access key, and the customer managed policy `infisical-provider-e2e` | All AWS kinds. The policy only allows SSM parameters under `/infisical-e2e/`, Secrets Manager secrets whose names start with `infisical-e2e`, the KMS key, and IAM users under the path `/infisical-e2e/` and their access keys. It cannot attach or write policies, so those users have no permissions. |
| Symmetric KMS key `alias/infisical-provider-e2e` | `ExternalAws`. A KMS key costs a monthly fee. |
| IAM role `infisical-provider-e2e-pam`, without permissions | PAM `AccountAwsIam`. It trusts the AWS accounts of Infisical Cloud, with the organization ID of the tests as the external ID, as [Infisical documents](https://infisical.com/docs/documentation/platform/pam/accounts/aws-iam). `run.sh` passes its ARN to the tests when the access key of the tests can read it; otherwise `AccountAwsIam` is not tested. |

The policy also lets the key import certificates into ACM and change the
listeners of the load balancers named `infisical-e2e-*`, for the certificate
syncs (see [EC2 servers](#ec2-servers)). ACM certificates have no names, so
the policy limits re-importing and deleting to the certificates with the tag
`InfisicalPkiSyncId`, which Infisical sets on the certificates it imports.
That only prevents accidents: the key can add the tag to any certificate.
**Use an AWS account for these tests only.**

```sh
INFISICAL_ORG_ID=<organization ID> test/e2e/aws-setup.sh us-east-1 >> e2e.env
```

`run.sh` creates the IAM users whose access keys the secret rotations rotate,
one per scope and run (`infisical-e2e-rotation-<run ID>-clus` and `-name`,
under the path `/infisical-e2e/`), because a user can only have two access
keys. Runs in parallel therefore never share a user. The AWS kinds need the
AWS CLI; without it, they are not tested.

Infisical keeps what the kinds wrote to AWS when they are deleted: the
secret syncs leave the parameters and secrets they synced, and the secret
rotations leave the access keys they created. After the tests, `run.sh`
deletes them with the access key of the tests, and deletes the rotation users
of the run with their access keys. Each run also deletes what runs that did
not clean up left, see [EC2 servers](#ec2-servers); for that, the policy also
allows `iam:ListUsers`, `ssm:DescribeParameters`,
`secretsmanager:ListSecrets`, `acm:ListCertificates` and
`acm:ListTagsForCertificate`. The certificate sync removes the certificate
it wrote to ACM when it is deleted; if it did not, `run.sh` deletes the
`e2e.example.com` certificates with the tag `InfisicalPkiSyncId` of the run's
syncs, and the next runs delete the unused ones older than two hours.

## EC2 servers

The app connections to PostgreSQL, MySQL, SQL Server, Oracle, LDAP and
LiteLLM, their secret rotations, and the MongoDB dynamic secret have no
gateway: Infisical Cloud must reach their servers over the internet. For
each run, `run.sh` starts one EC2 instance (`t3.large`, Amazon Linux 2023)
in the AWS account of the `INFISICAL_E2E_AWS_*` settings. Its user data,
`ec2-servers.sh`, runs the servers in containers with a random password for
the run, and creates the users that the rotations rotate, once per scope.
The LDAP server is Samba as an Active Directory domain controller, over LDAPS
on port 636: Infisical only rotates Active Directory passwords, and only
over LDAPS
([source](https://github.com/Infisical/infisical/blob/main/backend/src/ee/services/secret-rotation-v2/ldap-password/ldap-password-rotation-fns.ts)).
`run.sh` starts the instance before it creates the cluster, waits until port
8080 answers "ready" before the tests, and terminates the instance after
them. If the instance cannot start, or the servers are not ready after 15
minutes, the run warns, terminates the instance and skips the kinds that need
it; the other kinds are tested. The instance also terminates itself after two hours, and a run
terminates the instances of earlier runs that are older than that.

A new commit does not cancel the E2E run of the previous one
(`cancel-in-progress: false` in `.github/workflows/e2e-tests.yml`): the new
run waits until it finishes. A run that is cancelled anyway, by hand or
because a job times out, does not clean up: GitHub kills the job ten seconds
after it sends it SIGINT
([source](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-cancellation)).
So each run also deletes the rotation IAM users, SSM parameters and Secrets
Manager secrets of the tests that are older than two hours. It only deletes
the names that the fixtures use. The workflow stops the tests after 100
minutes (`timeout-minutes`), so that no run is still using them then. The Infisical
objects of a cancelled run stay: delete the ones with its run ID in their
name by hand.

`run.sh` starts the instance with the IAM role
`infisical-provider-e2e-servers`, never with the access key of the tests,
which Infisical gets too. The role has no access keys: the E2E workflow
assumes it with the OpenID Connect token of GitHub Actions (the job has the
permission `id-token: write`), and a local run assumes it with the AWS
credentials of the shell. It can only start, list and terminate the instances
tagged `purpose=provider-infisical-e2e-servers`, and only `t3.large` ones. Its security group
`infisical-provider-e2e-servers` lets only the
[outbound IP addresses of Infisical Cloud](https://infisical.com/docs/documentation/setup/networking)
reach the database ports, and everyone reach port 8080, which only answers
"ready". `aws-servers-setup.sh` creates both, once per account, in the
region of `INFISICAL_E2E_AWS_REGION` (or the region you give it):

```sh
test/e2e/aws-servers-setup.sh us-east-1
```

The role also creates the load balancer of the run for the certificate sync
`AwsElasticLoadBalancer`: an internal Application Load Balancer named
`infisical-e2e-<run ID>` with an HTTPS listener, whose default certificate is
a self-signed certificate that `run.sh` imports into ACM. Nothing connects to
it: Infisical only calls the AWS API for it. `run.sh` deletes it and the
certificate after the tests, and a run deletes the load balancers of earlier
runs that are older than two hours, and their certificates. The first load
balancer of an account also creates the service-linked role of Elastic Load
Balancing, which the role may create.

Without the AWS settings or the role, these kinds are not tested. An
instance costs a few cents per run (Unverified: the on-demand price of a
`t3.large` in us-east-1 is about $0.08 an hour).

## SSO

`organization` `SsoOidc` and `SsoSettings` exist once per organization.
`TestLifecycle` would create them twice, once per scope, and runs in
parallel would change the same settings. `TestSSO` tests them instead, one
after the other and in the cluster scope only, after `TestLifecycle`, while
the run holds the SSO lock: the SSM parameter `/infisical-e2e/locks/sso` in
the AWS account of the `INFISICAL_E2E_AWS_*` settings. SSM only creates the
parameter when it does not exist, so one run holds it at a time; the others
wait up to 25 minutes. `TestSSO` stops after 10 minutes, and the cleanup
of the run can take a few more minutes before it releases the lock, so a
lock older than 20 minutes belongs to a run that stopped without releasing
it, and a waiting run takes it over. Of several runs that find the same stale lock,
only the one that creates `/infisical-e2e/locks/sso-takeover-<run ID>`
takes it over. Without the AWS settings or `INFISICAL_E2E_PAID_PLAN=true`,
`TestSSO` does not run.

Run it only in an organization without SSO. The OIDC configuration of the
test is inactive, and SSO is never enforced, but deleting the objects deletes
the OIDC configuration of the organization and sets its SSO settings back to
their defaults. Sub-organizations cannot manage SSO. Assumption: both kinds
need a paid Infisical plan.

Creating `SsoSettings` writes every setting: what the fixture leaves out
takes its default, even if the organization had it on.

Infisical only accepts an SSO configuration in an organization that verified
an email domain ("Verify an email domain for this organization before adding
an SSO configuration."). Verify one in the organization settings, with a TXT
record at `_infisical-verification.<domain>`, and set
`INFISICAL_E2E_SSO_EMAIL_DOMAIN` to it. Without it, `TestSSO` does not test
`SsoOidc`.

## Login methods

| Login method | Test |
|---|---|
| Universal Auth | The ProviderConfigs `default` of `run.sh`, which every managed resource of the lifecycle test uses. |
| Universal Auth with `organization_slug` | The `SubOrganizationGroup` of the lifecycle test. |
| OIDC Auth, Secret and `InjectedIdentity` | `TestOIDCAuth`, see [OIDC auth](#oidc-auth). |
| OIDC Auth with a projected service account token of the cluster | `TestSelfHostedOIDC`, see [Self-hosted OIDC](#self-hosted-oidc). |
| OIDC Auth, `InjectedIdentity` with `spec.organizationSlug` | `TestOIDCAuth`, with `INFISICAL_E2E_PAID_PLAN=true`, see [OIDC auth](#oidc-auth). |
| Token Auth | The `login` step of the lifecycle test, with the token of the `TokenAuthToken` (its connection Secret). |
| Kubernetes Auth | The `login` step of the lifecycle test, as the identity of the `KubernetesAuth`, with the service account token of the provider pod. Infisical reviews the token with the Kubernetes API of the test cluster through the gateway of the test, so it needs `INFISICAL_E2E_PAID_PLAN=true`. |

The `login` step runs after the objects of each scope are reconciled. For
each method it creates a ProviderConfig, creates a Project through it, waits
until the Project is Ready (at most 5 minutes), and deletes it. A namespaced
`ProviderConfig` cannot use Kubernetes Auth, so the namespaced scope uses a
`ClusterProviderConfig` for it. A login step fails when the `TokenAuthToken`
or the `KubernetesAuth` is not Ready. A Project without an external name was
never created in Infisical, for example because the login failed, and the
provider cannot delete it either, so the test removes its finalizer first.
The cleanup of `run.sh` deletes the Projects of the login step before the
`TokenAuthToken` and the `KubernetesAuth` they log in with.

## OIDC auth

`TestOIDCAuth` logs in with OIDC auth through three ProviderConfigs that
`run.sh` creates, and creates and deletes a Project through each:

- the cluster scoped `ProviderConfig` `oidc`, with the identity in a Secret;
- the cluster scoped `ProviderConfig` `oidc-injected`, with
  `credentials.source: InjectedIdentity` and `spec.identityID`;
- the `ClusterProviderConfig` `oidc-injected` of `infisical.m.crossplane.io`,
  also with `InjectedIdentity`, for a namespaced Project.

With `INFISICAL_E2E_PAID_PLAN=true`, it also checks `spec.organizationSlug`:
the OIDC identity creates a SubOrganization through `oidc-injected`, then a
ProviderConfig with `InjectedIdentity` and the slug of that sub-organization
creates a Project, and a ProviderConfig with the slug of an organization that
does not exist must fail to log in. The OIDC identity needs an organization
role that can create sub-organizations.

The test only runs in GitHub Actions, when `INFISICAL_OIDC_IDENTITY_ID` is
set: Infisical fetches the keys of the token
issuer, so the issuer must be reachable from Infisical, which the service
account issuer of a kind cluster is not.

`run.sh` requests a GitHub Actions OIDC token with the audience `infisical`
(the job has the permission `id-token: write`), stores it in the Secret
`e2e-oidc-token`, and writes a new one every minute, because the tokens expire
after a few minutes. The provider pod mounts the Secret at
`/var/run/secrets/infisical`, where the provider reads the token on every
reconcile.

The OIDC auth of the identity is configured as follows:

| Setting | Value |
|---|---|
| OIDC Discovery URL and Issuer | `https://token.actions.githubusercontent.com` |
| Audiences | `infisical` |
| Subject | `repo:crossplane-contrib@65389701/provider-upjet-infisical@1472227127:*` |
| Claims | `repository_id: 1472227127`, `repository_owner_id: 65389701` |

The subject uses GitHub's immutable format with the numeric IDs of the owner
and the repository (`gh api repos/crossplane-contrib/provider-upjet-infisical/actions/oidc/customization/sub`).
Pull requests from forks get no OIDC token and do not run the test.

## Self-hosted OIDC

`TestSelfHostedOIDC` tests OIDC auth as on a cluster you run yourself (the
"Self-hosted Crossplane" section of
[docs/AUTHENTICATION.md](../../docs/AUTHENTICATION.md#self-hosted-crossplane)):
the provider pod gets a projected service account token with the audience
`infisical`, and Infisical fetches the keys of the service account issuer of
the cluster. The issuer of a kind cluster is not reachable from Infisical, so
`run.sh`:

1. creates the kind cluster with the service account issuer
   `https://<bucket>.s3.<region>.amazonaws.com/runs/<run ID>`;
2. copies the discovery document (`/.well-known/openid-configuration`) and
   the keys (`/openid/v1/jwks`) of the API server to that prefix of the
   public bucket;
3. after `TestOIDCAuth`, restarts the provider with
   `INFISICAL_OIDC_TOKEN_PATH` set to the projected token, which the
   DeploymentRuntimeConfig mounts at `/var/run/secrets/infisical-self-hosted`;
4. runs `TestSelfHostedOIDC`: with the ProviderConfig of the tests, it creates
   an Identity whose OIDC auth trusts the issuer, the audience `infisical`
   and the subject `system:serviceaccount:crossplane-system:<service account
   of the provider pod>`, then creates a Project through a ProviderConfig
   with `credentials.source: InjectedIdentity` that logs in as it;
5. deletes the objects of the run in S3 when it ends. A lifecycle rule of the
   bucket deletes what a run leaves after a day.

The test needs the AWS settings and the bucket, which
`oidc-issuer-setup.sh` creates once per account, after `aws-setup.sh`:

```sh
test/e2e/oidc-issuer-setup.sh us-east-1
```

Its name is `infisical-e2e-oidc-` and a hash of the account ID, so the issuer
URL in the logs does not show the account ID; `run.sh` derives the same name.
Anyone can read the objects of the bucket. They are discovery documents and
public keys, but use a dedicated AWS account anyway. Without the bucket, the
test is skipped with a warning.

## Run locally

You need Docker, Go and `jq`. The Makefile installs kind, Helm, kubectl and
the Crossplane CLI.

1. Put the settings into a file, for example `e2e.env` (do not commit it):

   ```sh
   INFISICAL_HOST=https://app.infisical.com
   INFISICAL_CLIENT_ID=...
   INFISICAL_CLIENT_SECRET=...
   INFISICAL_ORG_ID=...
   INFISICAL_USER_EMAIL=...
   # Optional:
   # INFISICAL_GITHUB_CONNECTION_ID=...
   # INFISICAL_GITHUB_REPO_OWNER=...
   # INFISICAL_GITHUB_REPO_NAME=...
   # The AWS settings, from test/e2e/aws-setup.sh:
   # INFISICAL_E2E_AWS_ACCESS_KEY_ID=...
   # INFISICAL_E2E_AWS_SECRET_ACCESS_KEY=...
   # INFISICAL_E2E_AWS_REGION=...
   # INFISICAL_E2E_AWS_KMS_KEY_ID=...
   ```

2. Build the provider image and package, then run the tests:

   ```sh
   make build
   E2E_ENV_FILE=$PWD/e2e.env make test-e2e CROSSPLANE_VERSION=2.5.0
   ```

`KEEP_CLUSTER=true` keeps the kind cluster after the run. The test results
(JSON and JUnit) and, after a failure, the diagnostics are written to
`_output/e2e/`.

## Add a test

Add a cluster scoped fixture to `testdata/` and an entry to `objects_test.go`.
The tests render the namespaced variant from the same fixture. Start the
fixture with the plan line (see above), and set `paidPlan` when the kind needs
a paid plan: run the test against an organization on the free plan with
`INFISICAL_E2E_PAID_PLAN=true` to find out. Mark objects that others need
without referencing them, such as an auth method that a client secret belongs
to, as `dependency`, so that they are created before and deleted after the
others. Mark objects that connect to a server through the gateway as
`gateway`, and add the server to `servers.yaml`.
