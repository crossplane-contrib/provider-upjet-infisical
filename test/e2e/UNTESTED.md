# Kinds without an end-to-end test

The e2e tests (see [README.md](README.md)) cover 102 of the provider's 173
kinds. This file lists the other 71 kinds and why they are not tested.

Every statement that was not checked against the code of this repository,
the Terraform docs or [README.md](README.md) is marked "Unverified" or
"Assumption". Nothing here was checked against the Infisical API.

## Summary

**Needs a third-party account: 58**

- **Azure, including Azure DevOps (10):**
  - App connections: AzureAppConfiguration, AzureBlobStorage,
    AzureClientSecrets, AzureDevops, AzureKeyVault.
  - Certificate sync: AzureKeyVault.
  - Rotation: AzureClientSecret.
  - Secret syncs: AzureAppConfiguration, AzureDevops, AzureKeyVault.
- **GCP (4):** app connection Gcp, certificate sync GcpCertificateManager,
  rotation GcpServiceAccountKey, secret sync GcpSecretManager.
- **Network appliances: F5, Kemp, NetScaler, Nutanix, Palo Alto (11):** 5 app
  connections and 6 certificate syncs. Each would need an appliance VM that
  the gateway reaches.
- **Cloudflare (4):** app connection, certificate sync CustomCertificate,
  secret syncs Pages and Workers.
- **SaaS services with two kinds each (18):** an app connection plus a secret
  sync or rotation for Bitbucket, CircleCI, Databricks, Datadog, Fly.io,
  GitLab, Render, Spacelift and Supabase.
- **DigiCert, Chef, 1Password (6):** 2 kinds each.
- **Single kinds (5):**
  - GitHub app connection.
  - MongoAtlas.
  - Openrouter.
  - Auth0 rotation: the provider has no Auth0 app connection kind.
  - ExternalCaAcme.

**Cannot be tested safely: 2**

- certmanager `User` and pam `User`: deleting the test object would remove
  the real membership of the test user.

**Other blockers: 11**

- **Windows or Active Directory server (6):** AppConnectionAdcs,
  AppConnectionWinrm, the WindowsServer certificate sync, ExternalCaAdcs,
  ExternalCaMicrosoftAdcs and AccountWindowsAd. Assumption: the kind nodes
  run Linux, so these need a Windows Server that the gateway reaches.
  ExternalCaAdcs also needs an app connection kind the provider does not
  have.
- **Verified email domain or DNS (5):** EmailDomainVerification, SsoOidc,
  SsoSaml, SsoLdap and SsoLdapGroupMap.

**What would unlock the most**

- **A verified email domain and a DNS zone** unlock the 5 domain kinds. A
  Route 53 hosted zone in the AWS test account could also cover
  ExternalCaAcme.
- **Azure and GCP accounts** unlock 14 kinds.

With both, 51 kinds remain, mostly paid SaaS and appliance kinds.

## How the list was made

The kinds of the provider are the cluster scoped CRDs,
`package/crds/*.infisical.crossplane.io_*.yaml` (the
`*.infisical.m.crossplane.io_*` files are the namespaced copies of the same
kinds). The tested kinds are the `shortGroup` and `kind` pairs of `objects`
and `ssoObjects` in `objects_test.go`. Run from the root of the repository:

```sh
comm -23 \
  <(for f in package/crds/*.infisical.crossplane.io_*.yaml; do
      echo "$(basename "$f" | cut -d. -f1) $(awk '/^    kind:/{print $2; exit}' "$f")"
    done | sort -u) \
  <(grep -o 'shortGroup: [A-Za-z]*, kind: "[A-Za-z0-9]*"' test/e2e/objects_test.go |
      sed -E 's/shortGroup: ([A-Za-z]*)Group, kind: "([A-Za-z0-9]*)"/\1 \2/' |
      awk '{print tolower($1), $2}' | sort -u)
```

The command does not list `organization` `SsoOidc`: it has an entry in
`objects_test.go`, but its test is skipped until the test organization
verifies an email domain, so it is counted as untested here.

| | Kinds |
|---|---|
| Kinds of the provider (cluster scoped CRDs) | 173 |
| Entries in `objects` and `ssoObjects` (a kind can appear more than once) | 110 |
| Tested kinds (distinct `shortGroup` and `kind`) | 102 |
| Untested kinds | 71 |

102 tested + 71 untested = 173.

The reasons are based on the docs of the Terraform provider v0.20.31
(`TERRAFORM_PROVIDER_VERSION` in the Makefile), which the provider is
generated from, and on the "Known gaps" of [README.md](README.md).

## Categories

- **(a) third-party account**: the kind needs an account of another service.
  Whether that service has a free tier was not checked: every "Free tier"
  note is Unverified.
- **(b) cannot be tested**: deleting it would change the organization outside
  the test.
- **(c) other**: see the reason. Most of these need a server that Infisical
  Cloud reaches over the internet, because the kind has no `gateway_id`.

## Counts

| Category | Kinds |
|---|---|
| (a) third-party account | 58 |
| (b) cannot be tested | 2 |
| (c) other | 11 |
| Total untested | 71 |

## Untested kinds

| API group | Kind | Category | What it needs / why | Terraform doc |
|---|---|---|---|---|
| `appconnection` | `AppConnectionAzureAppConfiguration` | a | Azure: Microsoft Entra ID app registration with a client secret (tenant ID, client ID, client secret). Free tier: Unverified, likely. | [`infisical_app_connection_azure_app_configuration`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_azure_app_configuration.md) |
| `appconnection` | `AppConnectionAzureBlobStorage` | a | Azure: a storage account and credentials for it. Free tier: Unverified, likely. | [`infisical_app_connection_azure_blob_storage`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_azure_blob_storage.md) |
| `appconnection` | `AppConnectionAzureClientSecrets` | a | Azure: Microsoft Entra ID app registration with a client secret (tenant ID, client ID, client secret). Free tier: Unverified, likely. | [`infisical_app_connection_azure_client_secrets`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_azure_client_secrets.md) |
| `appconnection` | `AppConnectionAzureDevops` | a | Azure DevOps: organization name and an access token, or an Entra ID app registration with a client secret. Free tier: Unverified, likely. | [`infisical_app_connection_azure_devops`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_azure_devops.md) |
| `appconnection` | `AppConnectionAzureKeyVault` | a | Azure: Microsoft Entra ID app registration with a client secret (tenant ID, client ID, client secret). Free tier: Unverified, likely. | [`infisical_app_connection_azure_key_vault`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_azure_key_vault.md) |
| `appconnection` | `AppConnectionBitbucket` | a | Bitbucket: account email and API token. Free tier: Unverified, likely. | [`infisical_app_connection_bitbucket`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_bitbucket.md) |
| `appconnection` | `AppConnectionChef` | a | Chef: organization, user name and user private key on a Chef server (`server_url` defaults to the hosted Chef API). Has a `gateway_id`, so a Chef Infra Server in the cluster could also work. Free tier: Unverified, likely not (trial at most). | [`infisical_app_connection_chef`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_chef.md) |
| `appconnection` | `AppConnectionCircleci` | a | CircleCI: personal API token. Free tier: Unverified, likely. | [`infisical_app_connection_circleci`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_circleci.md) |
| `appconnection` | `AppConnectionCloudflare` | a | Cloudflare: account ID and API token. Free tier: Unverified, likely. | [`infisical_app_connection_cloudflare`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_cloudflare.md) |
| `appconnection` | `AppConnectionDatabricks` | a | Databricks: workspace URL and a service principal (client ID, client secret). Free tier: Unverified, likely. | [`infisical_app_connection_databricks`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_databricks.md) |
| `appconnection` | `AppConnectionDatadog` | a | Datadog: API key, application key and site URL. Free tier: Unverified, likely. | [`infisical_app_connection_datadog`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_datadog.md) |
| `appconnection` | `AppConnectionDigicert` | a | DigiCert CertCentral: API key. Free tier: Unverified, likely not (trial at most). | [`infisical_app_connection_digicert`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_digicert.md) |
| `appconnection` | `AppConnectionF5BigIp` | a | F5 BIG-IP: management host, user name and password. The connection has a `gateway_id`, so the appliance would have to be reachable from the gateway in the cluster. Assumption: the appliance runs as a virtual machine, not as a container in kind. Free tier: Unverified, likely not (trial at most). | [`infisical_app_connection_f5_big_ip`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_f5_big_ip.md) |
| `appconnection` | `AppConnectionFlyio` | a | Fly.io: access token. Free tier: Unverified. | [`infisical_app_connection_flyio`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_flyio.md) |
| `appconnection` | `AppConnectionGcp` | a | GCP: a service account whose ID ends with the first two sections of the Infisical organization ID, which Infisical's own service account may impersonate (method `service-account-impersonation`). Free tier: Unverified, likely. | [`infisical_app_connection_gcp`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_gcp.md) |
| `appconnection` | `AppConnectionGithub` | a | GitHub: personal access token (method `pat`). `SecretSyncGithub` uses an existing connection from `INFISICAL_GITHUB_CONNECTION_ID` instead (README). Free tier: Unverified, likely. | [`infisical_app_connection_github`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_github.md) |
| `appconnection` | `AppConnectionGitlab` | a | GitLab: project, group or personal access token. Free tier: Unverified, likely. | [`infisical_app_connection_gitlab`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_gitlab.md) |
| `appconnection` | `AppConnectionKempLoadmaster` | a | Kemp LoadMaster: management host, user name and password. The connection has a `gateway_id`, so the appliance would have to be reachable from the gateway in the cluster. Assumption: the appliance runs as a virtual machine, not as a container in kind. Free tier: Unverified. | [`infisical_app_connection_kemp_loadmaster`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_kemp_loadmaster.md) |
| `appconnection` | `AppConnectionNetscaler` | a | NetScaler: management host, user name and password. The connection has a `gateway_id`, so the appliance would have to be reachable from the gateway in the cluster. Assumption: the appliance runs as a virtual machine, not as a container in kind. Free tier: Unverified. | [`infisical_app_connection_netscaler`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_netscaler.md) |
| `appconnection` | `AppConnectionNutanixPrismCentral` | a | Nutanix Prism Central: host and API key or user name and password. The connection has a `gateway_id`, so the appliance would have to be reachable from the gateway in the cluster. Assumption: the appliance runs as a virtual machine, not as a container in kind. Free tier: Unverified. | [`infisical_app_connection_nutanix_prism_central`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_nutanix_prism_central.md) |
| `appconnection` | `AppConnectionOnePassword` | a | 1Password: a 1Password Connect server URL and API token. No `gateway_id`, so the Connect server must be reachable from the internet. Free tier: Unverified, likely not (trial at most). | [`infisical_app_connection_1password`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_1password.md) |
| `appconnection` | `AppConnectionPaloAltoNetworks` | a | Palo Alto Networks firewall or Panorama: host and credentials. The connection has a `gateway_id`, so the appliance would have to be reachable from the gateway in the cluster. Free tier: Unverified, likely not (trial at most). | [`infisical_app_connection_palo_alto_networks`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_palo_alto_networks.md) |
| `appconnection` | `AppConnectionRender` | a | Render: API key. Free tier: Unverified, likely. | [`infisical_app_connection_render`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_render.md) |
| `appconnection` | `AppConnectionSpacelift` | a | Spacelift: API URL, API key ID and secret. Free tier: Unverified, likely. | [`infisical_app_connection_spacelift`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_spacelift.md) |
| `appconnection` | `AppConnectionSupabase` | a | Supabase: access key. Free tier: Unverified, likely. | [`infisical_app_connection_supabase`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_supabase.md) |
| `certificatesync` | `AzureKeyVault` | a | Azure: a Key Vault and an `AppConnectionAzureKeyVault` (app registration with a client secret). Free tier: Unverified, likely. | [`infisical_certificate_sync_azure_key_vault`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/certificate_sync_azure_key_vault.md) |
| `certificatesync` | `Chef` | a | Chef: an `AppConnectionChef` and a data bag name. Free tier: Unverified, likely not (trial at most). | [`infisical_certificate_sync_chef`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/certificate_sync_chef.md) |
| `certificatesync` | `CloudflareCustomCertificate` | a | Cloudflare: an `AppConnectionCloudflare` and the zone ID of a domain. Unverified: custom SSL certificates need a paid Cloudflare plan. | [`infisical_certificate_sync_cloudflare_custom_certificate`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/certificate_sync_cloudflare_custom_certificate.md) |
| `certificatesync` | `F5BigIp` | a | F5 BIG-IP: an `AppConnectionF5BigIp` and a partition or SSL profile. Free tier: Unverified, likely not (trial at most). | [`infisical_certificate_sync_f5_big_ip`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/certificate_sync_f5_big_ip.md) |
| `certificatesync` | `GcpCertificateManager` | a | GCP: an `AppConnectionGcp` and a project with Certificate Manager. Free tier: Unverified, likely. | [`infisical_certificate_sync_gcp_certificate_manager`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/certificate_sync_gcp_certificate_manager.md) |
| `certificatesync` | `KempLoadmaster` | a | Kemp LoadMaster: an `AppConnectionKempLoadmaster` (optionally a virtual service). Free tier: Unverified. | [`infisical_certificate_sync_kemp_loadmaster`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/certificate_sync_kemp_loadmaster.md) |
| `certificatesync` | `Netscaler` | a | NetScaler: an `AppConnectionNetscaler` (optionally an SSL vServer). Free tier: Unverified. | [`infisical_certificate_sync_netscaler`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/certificate_sync_netscaler.md) |
| `certificatesync` | `NutanixPrismCentral` | a | Nutanix Prism Central: an `AppConnectionNutanixPrismCentral` and a cluster ID. Free tier: Unverified. | [`infisical_certificate_sync_nutanix_prism_central`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/certificate_sync_nutanix_prism_central.md) |
| `certificatesync` | `PaloAltoNetworksSslTlsProfile` | a | Palo Alto Networks: an `AppConnectionPaloAltoNetworks` and an SSL/TLS profile. Free tier: Unverified, likely not (trial at most). | [`infisical_certificate_sync_palo_alto_networks_ssl_tls_profile`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/certificate_sync_palo_alto_networks_ssl_tls_profile.md) |
| `certificatesync` | `PaloAltoNetworks` | a | Palo Alto Networks: an `AppConnectionPaloAltoNetworks`. Free tier: Unverified, likely not (trial at most). | [`infisical_certificate_sync_palo_alto_networks`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/certificate_sync_palo_alto_networks.md) |
| `certmanager` | `ExternalCaAcme` | a | An ACME CA directory URL and a DNS zone for the DNS-01 challenge (`dns_provider`: `route53`, `cloudflare` or `dns-made-easy`) with its app connection. Could use the tested `AppConnectionAws` with a Route 53 hosted zone of a domain the tests own. Unverified: Let's Encrypt (staging) is free; a Route 53 hosted zone and a domain cost a fee. | [`infisical_cert_manager_external_ca_acme`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/cert_manager_external_ca_acme.md) |
| `certmanager` | `ExternalCaDigicert` | a | DigiCert CertCentral: an `AppConnectionDigicert`, organization ID and product name ID. Free tier: Unverified, likely not (trial at most). | [`infisical_cert_manager_external_ca_digicert`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/cert_manager_external_ca_digicert.md) |
| `dynamicsecret` | `MongoAtlas` | a | MongoDB Atlas: project ID (`group_id`) and an admin API key pair. Free tier: Unverified, likely. | [`infisical_dynamic_secret_mongo_atlas`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/dynamic_secret_mongo_atlas.md) |
| `dynamicsecret` | `Openrouter` | a | OpenRouter: an API key that can create keys. Free tier: Unverified. | [`infisical_dynamic_secret_openrouter`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/dynamic_secret_openrouter.md) |
| `secretrotation` | `SecretRotationAuth0ClientSecret` | a | Auth0: an Auth0 app connection and the client ID of an Auth0 application. The provider has no kind for the Auth0 app connection (Terraform provider v0.20.31 has no `app_connection_auth0` resource), so it would have to be created outside the provider and passed in as a setting, like the GitHub connection. Free tier: Unverified, likely. | [`infisical_secret_rotation_auth0_client_secret`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_rotation_auth0_client_secret.md) |
| `secretrotation` | `SecretRotationAzureClientSecret` | a | Azure: an `AppConnectionAzureClientSecrets` and the object ID and client ID of an app registration whose client secret is rotated. Free tier: Unverified, likely. | [`infisical_secret_rotation_azure_client_secret`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_rotation_azure_client_secret.md) |
| `secretrotation` | `SecretRotationDatadogApiKey` | a | Datadog: an `AppConnectionDatadog`. Free tier: Unverified, likely. | [`infisical_secret_rotation_datadog_api_key`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_rotation_datadog_api_key.md) |
| `secretrotation` | `SecretRotationGcpServiceAccountKey` | a | GCP: an `AppConnectionGcp` and a service account whose keys are rotated. Free tier: Unverified, likely. | [`infisical_secret_rotation_gcp_service_account_key`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_rotation_gcp_service_account_key.md) |
| `secretsync` | `SecretSyncAzureAppConfiguration` | a | Azure: an `AppConnectionAzureAppConfiguration` and an App Configuration store URL. Free tier: Unverified, likely. | [`infisical_secret_sync_azure_app_configuration`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_sync_azure_app_configuration.md) |
| `secretsync` | `SecretSyncAzureDevops` | a | Azure DevOps: an `AppConnectionAzureDevops` and a project ID. Free tier: Unverified, likely. | [`infisical_secret_sync_azure_devops`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_sync_azure_devops.md) |
| `secretsync` | `SecretSyncAzureKeyVault` | a | Azure: an `AppConnectionAzureKeyVault` and a Key Vault URL. Free tier: Unverified, likely. | [`infisical_secret_sync_azure_key_vault`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_sync_azure_key_vault.md) |
| `secretsync` | `SecretSyncBitbucket` | a | Bitbucket: an `AppConnectionBitbucket`, a workspace and a repository. Free tier: Unverified, likely. | [`infisical_secret_sync_bitbucket`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_sync_bitbucket.md) |
| `secretsync` | `SecretSyncCircleci` | a | CircleCI: an `AppConnectionCircleci`, an organization and a project. Free tier: Unverified, likely. | [`infisical_secret_sync_circleci`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_sync_circleci.md) |
| `secretsync` | `SecretSyncCloudflarePages` | a | Cloudflare: an `AppConnectionCloudflare` and a Pages project. Free tier: Unverified, likely. | [`infisical_secret_sync_cloudflare_pages`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_sync_cloudflare_pages.md) |
| `secretsync` | `SecretSyncCloudflareWorkers` | a | Cloudflare: an `AppConnectionCloudflare` and a Workers script. Free tier: Unverified, likely. | [`infisical_secret_sync_cloudflare_workers`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_sync_cloudflare_workers.md) |
| `secretsync` | `SecretSyncDatabricks` | a | Databricks: an `AppConnectionDatabricks` and a secret scope. Free tier: Unverified, likely. | [`infisical_secret_sync_databricks`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_sync_databricks.md) |
| `secretsync` | `SecretSyncFlyio` | a | Fly.io: an `AppConnectionFlyio` and an app. Free tier: Unverified. | [`infisical_secret_sync_flyio`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_sync_flyio.md) |
| `secretsync` | `SecretSyncGcpSecretManager` | a | GCP: an `AppConnectionGcp` and a project with Secret Manager. Free tier: Unverified, likely. | [`infisical_secret_sync_gcp_secret_manager`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_sync_gcp_secret_manager.md) |
| `secretsync` | `SecretSyncGitlab` | a | GitLab: an `AppConnectionGitlab` and a project or group. Free tier: Unverified, likely. | [`infisical_secret_sync_gitlab`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_sync_gitlab.md) |
| `secretsync` | `SecretSyncOnePassword` | a | 1Password: an `AppConnectionOnePassword` and a vault ID. Free tier: Unverified, likely not (trial at most). | [`infisical_secret_sync_1password`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_sync_1password.md) |
| `secretsync` | `SecretSyncRender` | a | Render: an `AppConnectionRender` and a service ID. Free tier: Unverified, likely. | [`infisical_secret_sync_render`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_sync_render.md) |
| `secretsync` | `SecretSyncSpacelift` | a | Spacelift: an `AppConnectionSpacelift` and a context. Free tier: Unverified, likely. | [`infisical_secret_sync_spacelift`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_sync_spacelift.md) |
| `secretsync` | `SecretSyncSupabase` | a | Supabase: an `AppConnectionSupabase` and a project ID. Free tier: Unverified, likely. | [`infisical_secret_sync_supabase`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/secret_sync_supabase.md) |
| `certmanager` | `User` | b | Would add the user of `INFISICAL_USER_EMAIL` and remove their real membership when the object is deleted, also when they were a member before the test (README, Known gaps). | [`infisical_cert_manager_user`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/cert_manager_user.md) |
| `pam` | `User` | b | Would add the user of `INFISICAL_USER_EMAIL` and remove their real membership when the object is deleted, also when they were a member before the test (README, Known gaps). | [`infisical_pam_user`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/pam_user.md) |
| `appconnection` | `AppConnectionAdcs` | c | A Microsoft AD CS server that the gateway reaches (`gateway_id` is required). Same blocker as `AppConnectionWinrm`: the kind nodes run Linux (Assumption), so it needs a Windows Server machine. | [`infisical_app_connection_adcs`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_adcs.md) |
| `appconnection` | `AppConnectionWinrm` | c | Windows host with WinRM, which the connection can only reach through a gateway (doc). Assumption: the kind nodes run Linux, so the host cannot run in the cluster; it would need a Windows Server machine that the gateway reaches. | [`infisical_app_connection_winrm`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/app_connection_winrm.md) |
| `certificatesync` | `WindowsServer` | c | A `winrm` (or `ldap`) app connection and a Windows server to write the files to. Same blocker as `AppConnectionWinrm`. `AppConnectionLdap` has no `gateway_id` in Terraform provider v0.20.31, but the doc says the LDAP connection must have a gateway. | [`infisical_certificate_sync_windows_server`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/certificate_sync_windows_server.md) |
| `certmanager` | `ExternalCaAdcs` | c | A Microsoft Active Directory Certificate Services server and an "Azure ADCS" app connection (`azure_adcs_connection_id`). The provider has no kind for that app connection (Terraform provider v0.20.31 has no `app_connection_azure_adcs` resource), so it would have to be created outside the provider and passed in as a setting. | [`infisical_cert_manager_external_ca_adcs`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/cert_manager_external_ca_adcs.md) |
| `certmanager` | `ExternalCaMicrosoftAdcs` | c | An `AppConnectionAdcs`: Infisical checks through the gateway that it can list the certificate templates of the CA when it creates the CA (doc). Same blocker as `AppConnectionAdcs`. | [`infisical_cert_manager_external_ca_microsoft_adcs`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/cert_manager_external_ca_microsoft_adcs.md) |
| `organization` | `EmailDomainVerification` | c | A DNS zone of a domain the tests control, to publish the TXT record of `EmailDomain` (doc). Could use a Route 53 hosted zone in the AWS test account. | [`infisical_email_domain_verification`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/email_domain_verification.md) |
| `organization` | `SsoLdapGroupMap` | c | Not tested yet. Needs an `SsoLdap`. | [`infisical_sso_ldap_group_map`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/sso_ldap_group_map.md) |
| `organization` | `SsoLdap` | c | Infisical only accepts an SSO configuration in an organization that verified an email domain ([`assertOrgHasVerifiedEmailDomain`](https://github.com/Infisical/infisical/blob/main/backend/src/ee/services/email-domain/email-domain-fns.ts)), which the test organization has not. Then it could use the Samba AD domain controller of the EC2 servers, and run in `TestSSO`, because an organization has at most one LDAP configuration. | [`infisical_sso_ldap`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/sso_ldap.md) |
| `organization` | `SsoOidc` | c | `TestSSO` has a test, which is skipped: Infisical only accepts an SSO configuration in an organization that verified an email domain ([`assertOrgHasVerifiedEmailDomain`](https://github.com/Infisical/infisical/blob/main/backend/src/ee/services/email-domain/email-domain-fns.ts)). It runs when `INFISICAL_E2E_SSO_EMAIL_DOMAIN` names one (see [README.md](README.md#sso)). | [`infisical_sso_oidc`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/sso_oidc.md) |
| `organization` | `SsoSaml` | c | Same blocker as `SsoOidc`: Infisical only accepts an SSO configuration in an organization that verified an email domain. Then it could run in `TestSSO`, because an organization has at most one SAML configuration. | [`infisical_sso_saml`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/sso_saml.md) |
| `pam` | `AccountWindowsAd` | c | An Active Directory domain controller (`dc_address`, `domain`) that the gateway reaches; Infisical tests the connection when it creates the account (doc). Same blocker as `AppConnectionWinrm`: the kind nodes run Linux (Assumption). | [`infisical_pam_account_windows_ad`](https://github.com/Infisical/terraform-provider-infisical/blob/v0.20.31/docs/resources/pam_account_windows_ad.md) |

## Notes

- Assumption: the untested secret rotations and dynamic secrets need the
  paid Infisical plan, like the tested `SecretRotationAwsIamUserSecret` and
  `AwsIam` (README).
- Assumption: Infisical checks the credentials of an app connection when it
  creates it, so fake credentials would not make these kinds ready.
