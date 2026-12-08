# Authentication

The provider logs in to Infisical as a
[machine identity](https://infisical.com/docs/documentation/platform/identities/machine-identities).
A `ProviderConfig` points to a Kubernetes Secret whose `credentials` key holds
a JSON document with one of these auth methods. OIDC Auth can instead use
`credentials.source: InjectedIdentity` and `spec.identityID`, with no Secret.

| Method | `credentials` | Cluster scoped ProviderConfig only | Tested end to end by the [e2e tests](../test/e2e/README.md#login-methods) |
|---|---|---|---|
| [Universal Auth](https://infisical.com/docs/documentation/platform/identities/universal-auth) | `{"auth":{"universal":{"client_id":"…","client_secret":"…"}}}` | No | Yes: the ProviderConfig of the tests |
| [OIDC Auth](https://infisical.com/docs/documentation/platform/identities/oidc-auth/general) | `source: InjectedIdentity` and `spec.identityID`, or `{"auth":{"oidc":{"identity_id":"…"}}}` | Yes | Yes, both forms, with a GitHub Actions OIDC token (`TestOIDCAuth`) |
| [Kubernetes Auth](https://infisical.com/docs/documentation/platform/identities/kubernetes-auth) | `{"auth":{"kubernetes":{"identity_id":"…"}}}` | Yes | Yes: the lifecycle test logs in with the service account token of the provider pod (needs the paid plan of the tests) |
| [Token Auth](https://infisical.com/docs/documentation/platform/identities/token-auth) | `{"auth":{"token":"…"}}` | No | Yes: the lifecycle test logs in with the token of a `TokenAuthToken` |

"Cluster scoped ProviderConfig" means the `ProviderConfig` of
`infisical.crossplane.io` or the `ClusterProviderConfig` of
`infisical.m.crossplane.io`. A namespaced `ProviderConfig` of
`infisical.m.crossplane.io` that uses OIDC Auth or Kubernetes Auth fails with
`a namespaced ProviderConfig cannot use ...`, see [Security](#security).

The [README](../README.md#-configuring-credentials) has complete examples of
the Secret and the `ProviderConfig` for each method.

Universal Auth and Token Auth keep a long-lived secret in the cluster. OIDC
Auth needs no secret: the identity trusts tokens of an issuer, and the
provider sends a short-lived token of that issuer.

## Organization

The login is scoped to the organization the machine identity was created in.
To scope it to another organization the identity has access to, such as a
sub-organization, add `organization_slug` to the `auth` object:

```json
{"auth":{"organization_slug":"my-sub-org","universal":{"client_id":"…","client_secret":"…"}}}
```

The provider passes it to the Terraform provider, which sends it with the
login. Universal Auth, OIDC Auth and Kubernetes Auth honor it; a token of
Token Auth is already scoped to the organization it was minted for. Use a
separate ProviderConfig for each organization. A `SubOrganizationGroup` needs
one: Infisical links the group into the organization of the session, so its
`providerConfigRef` must name a ProviderConfig scoped to the target
sub-organization.

With `credentials.source: InjectedIdentity` there is no Secret: set
`spec.organizationSlug` instead. The API server rejects `spec.organizationSlug`
with any other source.

```yaml
apiVersion: infisical.crossplane.io/v1beta1
kind: ProviderConfig
metadata:
  name: my-sub-org
spec:
  host: https://app.infisical.com
  identityID: <ID of the machine identity>
  organizationSlug: my-sub-org
  credentials:
    source: InjectedIdentity
```

`organization_slug` and `spec.organizationSlug` are new in the first release
after v0.1.3. The e2e tests use both: the `SubOrganizationGroup` test logs in
with Universal Auth to the sub-organization it creates, and `TestOIDCAuth`
logs in with `InjectedIdentity` to a sub-organization that the OIDC identity
creates, and checks that a slug of an organization that does not exist fails
the login.

## OIDC Auth

### How it works

```mermaid
sequenceDiagram
    participant Issuer as Token issuer
    participant Pod as Provider pod
    participant Infisical
    Issuer->>Pod: Short-lived JWT, mounted as a file
    Note over Pod: Reads the file on every reconcile<br/>(INFISICAL_OIDC_TOKEN_PATH, default<br/>/var/run/secrets/infisical/token)
    Pod->>Infisical: Log in as identity_id with the JWT
    Infisical->>Issuer: Fetch the OIDC discovery document and keys
    Note over Infisical: Check issuer, audience, subject<br/>and claims of the identity
    Infisical-->>Pod: Infisical access token
    Pod->>Infisical: Manage the resources
```

1. Something outside the provider writes a short-lived JWT into a file in the
   provider pod: the kubelet for a service account token, or Upbound for the
   Upbound OIDC token.
2. The provider reads the file on every reconcile, so a token that rotates
   keeps working. The path is `/var/run/secrets/infisical/token`, or the
   value of the `INFISICAL_OIDC_TOKEN_PATH` environment variable of the
   provider pod. Neither the ProviderConfig nor the credentials Secret can
   change the path.
3. Infisical fetches the issuer's OIDC discovery document and signing keys.
   **The issuer must be reachable from Infisical.** For Infisical Cloud, that
   means from the internet.
4. Infisical checks the token against the OIDC Auth settings of the identity
   and returns an access token.

### Security

All ProviderConfigs that use OIDC Auth share the token of the provider pod.
Scoping the identity's subject and claims to the provider pod keeps other
workloads out, but not other ProviderConfigs:

- **A ProviderConfig can log in as any trusting identity.** An identity ID is
  not a secret. Whoever writes the ProviderConfig picks the identity, and can
  log in as every identity that trusts the token of the provider pod.
- **A ProviderConfig chooses where the token goes.** The provider sends the
  token to the `spec.host` of the ProviderConfig. A ProviderConfig whose host
  is a server of the attacker receives the token, which works against
  Infisical until it expires, because the audience does not depend on the
  host.

Kubernetes Auth has the same two properties, and its Secret can also name
the file that the provider sends (`service_account_token_path`).

For this reason only cluster scoped ProviderConfigs (the `ProviderConfig` of
`infisical.crossplane.io` and the `ClusterProviderConfig` of
`infisical.m.crossplane.io`) can use OIDC Auth or Kubernetes Auth, in either
form. The provider refuses them in a namespaced `ProviderConfig`, which users
with access to a single namespace can usually create. This applies to the
Secret form as well, because a namespaced `ProviderConfig` could otherwise
point to a Secret in its own namespace.

What remains: anyone who can create a cluster scoped ProviderConfig can act
as every identity that trusts the provider pod, and can send the token to a
host of their choice. Grant that permission only to the operators of the
provider, or give each team its own provider installation with its own
identity. The provider does not restrict the hosts it sends the token to.

### The OIDC ProviderConfig

The same in every deployment mode. With `credentials.source:
InjectedIdentity`, the identity is a field of the ProviderConfig and no
Secret is needed:

```yaml
apiVersion: infisical.crossplane.io/v1beta1
kind: ProviderConfig
metadata:
  name: default
spec:
  host: https://app.infisical.com
  identityID: <ID of the machine identity>
  credentials:
    source: InjectedIdentity
```

For namespaced managed resources, use a `ClusterProviderConfig`:

```yaml
apiVersion: infisical.m.crossplane.io/v1beta1
kind: ClusterProviderConfig
metadata:
  name: default
spec:
  host: https://app.infisical.com
  identityID: <ID of the machine identity>
  credentials:
    source: InjectedIdentity
```

The API server rejects `identityID` with any other source, and
`InjectedIdentity` without `identityID`. `InjectedIdentity` always means OIDC
Auth with the token file of the provider pod.

The identity can also come from a Secret, as before:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: infisical-oidc-creds
  namespace: crossplane-system
type: Opaque
stringData:
  credentials: |
    {
      "auth": {
        "oidc": {
          "identity_id": "<ID of the machine identity>"
        }
      }
    }
---
apiVersion: infisical.crossplane.io/v1beta1
kind: ProviderConfig
metadata:
  name: default
spec:
  host: https://app.infisical.com
  credentials:
    source: Secret
    secretRef:
      name: infisical-oidc-creds
      namespace: crossplane-system
      key: credentials
```

The deployment modes differ in where the token comes from, and in the OIDC
Auth settings of the identity.

### Upbound Cloud

Tested on an Upbound Cloud control plane with provider v0.1.1, with the
identity in a Secret: a Project created through that ProviderConfig became
Ready and was deleted. `credentials.source: InjectedIdentity` needs v0.1.3 or
later; the e2e tests cover it with a GitHub Actions token, see
[CI with GitHub Actions](#ci-with-github-actions).

Upbound injects an
[Upbound OIDC token](https://docs.upbound.io/manuals/platform/oidc/) into
every provider pod on Upbound Cloud Spaces, at
`/var/run/secrets/upbound.io/provider/token`. No ServiceAccount or volume is
needed: set the audience of the token with an annotation, and point the
provider to the file.

```yaml
apiVersion: pkg.crossplane.io/v1beta1
kind: DeploymentRuntimeConfig
metadata:
  name: infisical-upbound-oidc
spec:
  deploymentTemplate:
    spec:
      selector: {}
      template:
        metadata:
          annotations:
            proidc.cloud-spaces.upbound.io/audience: infisical
        spec:
          containers:
            - name: package-runtime
              env:
                - name: INFISICAL_OIDC_TOKEN_PATH
                  value: /var/run/secrets/upbound.io/provider/token
---
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: provider-infisical
spec:
  # InjectedIdentity needs v0.1.3 or later; use the latest release.
  package: xpkg.upbound.io/crossplane-contrib/provider-infisical:v0.1.3
  runtimeConfigRef:
    name: infisical-upbound-oidc
```

OIDC Auth settings of the identity:

| Setting | Value |
|---|---|
| OIDC Discovery URL and Issuer | `https://proidc.upbound.io` |
| Audiences | `infisical` |
| Subject | `mcp:<organization>/<control plane>:provider:provider-infisical` |

The last part of the subject is the name of the `Provider` object. Upbound
can also issue
[group scoped subjects](https://docs.upbound.io/manuals/platform/oidc/);
the subject then contains the space and the group as well. Upbound documents
the Upbound OIDC token for Upbound Cloud Spaces only.

### Self-hosted Crossplane

Tested by the e2e tests (`TestSelfHostedOIDC`) on a kind cluster whose
service account issuer is published in S3, with the projected token below.
See [test/e2e/README.md](../test/e2e/README.md#self-hosted-oidc).

On a cluster you run yourself, mount a
[projected service account token](https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/#launch-a-pod-using-service-account-token-projection)
with the audience `infisical` at `/var/run/secrets/infisical`:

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

OIDC Auth settings of the identity:

| Setting | Value |
|---|---|
| OIDC Discovery URL and Issuer | The service account issuer of the cluster |
| Audiences | `infisical` |
| Subject | `system:serviceaccount:<provider namespace>:provider-infisical` |

The service account issuer must be reachable from Infisical. The issuers of
managed clusters such as EKS, GKE and AKS are public; on AKS,
[enable the OIDC issuer](https://learn.microsoft.com/en-us/azure/aks/use-oidc-issuer)
first (`--enable-oidc-issuer`). The issuer of a local
cluster such as kind is not, unless you publish its discovery document and
keys yourself.

### CI with GitHub Actions

Tested by the e2e tests (`TestOIDCAuth`), with the identity in a Secret and
with `credentials.source: InjectedIdentity`, in a cluster scoped
`ProviderConfig` and a `ClusterProviderConfig`. See
[test/e2e/README.md](../test/e2e/README.md#oidc-auth).

A GitHub Actions job with the permission `id-token: write` can request a
GitHub Actions OIDC token with the audience `infisical`, store it in a Secret,
and mount that Secret into the provider pod at `/var/run/secrets/infisical`.
The tokens expire after a few minutes, so the job has to write a new one
regularly. The identity trusts the issuer
`https://token.actions.githubusercontent.com` and the subject of the
repository.
