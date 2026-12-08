# Develop

## Add a new resource from Terraform

The example adds `infisical_secret_sync_aws_parameter_store`.

1. **Find the resource name** in `config/schema.json`.
   If the resource is not there, increase `TERRAFORM_PROVIDER_VERSION` in the
   `Makefile`.
   Every resource of `config/schema.json` must be configured:
   `TestProviders` in `config/provider_test.go` fails for a resource that is
   not.

2. **Add the external name** in `config/external_name.go`:

   ```go
   "infisical_secret_sync_aws_parameter_store": config.IdentifierFromProvider,
   ```

   If the Terraform Read fails when the ID is empty, use
   `withPlaceholderID(config.IdentifierFromProvider)`.

3. **Set the kind, group and references** in `config/<group>/config.go`:

   ```go
   p.AddResourceConfigurator("infisical_secret_sync_aws_parameter_store", func(r *config.Resource) {
       r.Kind = "SecretSyncAwsParameterStore"
       r.ShortGroup = "secretsync"
       r.References["project_id"] = config.Reference{TerraformName: "infisical_project"}
   })
   ```

   For a new group, add a new `config/<group>/` package, and add its
   `Configure` to `config/provider.go`.

4. **Generate the code:**

   ```sh
   make generate
   ```

   This generates a cluster scoped kind in `apis/cluster/` and a namespaced
   kind in `apis/namespaced/`, both with the API version `v1beta1`.

5. **Build and test:**

   ```sh
   make reviewable
   make build
   ```

6. **Add e2e tests** (optional): add a cluster scoped fixture to
   `test/e2e/testdata/` and an entry to `test/e2e/objects_test.go`. The test
   also creates the namespaced kind from the same fixture.

7. **Commit** the config changes and all the generated files.

## Update the Terraform provider

The provider runs the Terraform provider in-process (no-fork): it imports the
Terraform Plugin Framework provider from the fork
`github.com/humoflife/terraform-provider-infisical`. The provider code of the
upstream module is internal, so the fork adds the exported package `xpprovider`
on a branch per release, such as `xpprovider-0.20.31`, and declares the fully
qualified module path
`github.com/humoflife/terraform-provider-infisical` (upstream declares
`terraform-provider-infisical`, which makes `go mod verify` fail with
`missing ziphash`). The fork tags are named after the release they are based
on, for example `v0.20.31-xp.1`. Fixes of the fork go onto the same branch and
get the next tag, such as `v0.20.31-xp.2`.

1. Set `TERRAFORM_PROVIDER_VERSION` in the `Makefile`. `make generate` takes
   the schema and the docs from this release.
2. In the fork, create the branch `xpprovider-<version>` from the release
   tag, cherry-pick the commit that adds `xpprovider`, rewrite the module path
   to `github.com/humoflife/terraform-provider-infisical` in `go.mod` and all
   imports, run `gofmt -w`, cherry-pick the fixes of the previous fork branch
   that upstream does not have yet (`git log v<old>..v<old>-xp.<n>`), tag it
   `v<version>-xp.1`, and require that tag in
   `go.mod`
   (`go get github.com/humoflife/terraform-provider-infisical@<tag>`). Then run
   `go mod tidy`.
3. Run `make generate`.
4. Look at the changes in `package/crds/`. If a field of an existing kind is
   removed or changes its type, that is a breaking change for users.

## Upjet fixes that are not released

`go.mod` requires upjet at a commit of its `main` branch, through a Go
pseudo-version, while a fix that the provider needs is merged in upjet but not
released. provider-upjet-aws, -gcp and -azure do the same.

The current commit, `458b2e013aeb`, has the fix of
[crossplane/upjet#782](https://github.com/crossplane/upjet/pull/782): without
it, a reconcile that starts while an async create finishes can overwrite the
state of the new resource, which is then created a second time or keeps the
placeholder ID. No upjet release has it yet; the latest is v2.5.1.

A pseudo-version of a commit after v2.5.1 starts with `v2.5.1-0.`, which Go
sorts before `v2.5.1`, so Renovate would offer `v2.5.1` as an update that
drops the fix. A rule in `.github/renovate.json5` keeps Renovate from offering
the v2.5 releases; it still offers newer commits of `main` and v2.6.0. When an
upjet release has the fix, require it with
`go get github.com/crossplane/upjet/v2@<tag>`, run `go mod tidy`, and remove
the rule.

## Test examples with uptest

The examples in `examples/` are tested with
[uptest](https://github.com/crossplane/uptest), as in the other upjet
providers. Nothing runs on its own: a maintainer (write access) starts a run
with a comment on the pull request, after reviewing it, because the run uses
the repository secrets with the code of the pull request:

```text
/test-examples="examples/project/cluster/v1beta1/project.yaml"
/test-examples="examples/secret,examples/kms/namespaced"
```

Paths are files or directories under `examples/`, separated by commas. The
**End to End Testing** workflow builds the provider, deploys it to a kind
cluster, applies the examples, waits until they are ready, deletes them, and
reports a status check `Uptest-<examples>` on the pull request.

The workflow uses the secrets of the e2e tests (`E2E_INFISICAL_HOST`,
`INFISICAL_CLIENT_ID`, `INFISICAL_CLIENT_SECRET`, and for the
`${data.<key>}` values of the examples `INFISICAL_ORG_ID`,
`INFISICAL_USER_EMAIL`, the GitHub and the `INFISICAL_E2E_AWS_*` settings).
`cluster/test/datasource.sh` maps them to the data keys. Keys of other
accounts go into the secret `UPTEST_DATASOURCE`, as YAML lines
`<key>: <value>`.

To run examples locally, set the same variables and run:

```sh
mkdir -p .work && cluster/test/datasource.sh > .work/uptest-datasource.yaml
make e2e UPTEST_DATASOURCE_PATH=.work/uptest-datasource.yaml \
  UPTEST_EXAMPLE_LIST=examples/project/cluster/v1beta1/project.yaml
```

`make e2e` creates the kind cluster `local-dev` and leaves it running; delete
it with `make controlplane.down`.

## Runbook: test all examples

This is the procedure for testing every example in `examples/`, for example
before a release. Only a few examples have run against Infisical so far; all
of them pass a server-side dry run against the CRDs.

### Before you start

- An Infisical organization with a paid plan. The first line of an example
  says which plan it needs, as `# Infisical plan: free` or
  `# Infisical plan: paid (<feature>)`. Examples without that line have not
  been run yet, so their plan is unknown: run them in the paid organization.
- A machine identity with universal auth that can manage the organization,
  as for the e2e tests (see `test/e2e/README.md`). Some cert manager and PAM
  kinds also need the identity to be a member of those products.
- The settings of [Test examples with uptest](#test-examples-with-uptest):
  `INFISICAL_HOST`, `INFISICAL_CLIENT_ID`, `INFISICAL_CLIENT_SECRET`,
  `INFISICAL_ORG_ID`, `INFISICAL_USER_EMAIL`, and the `INFISICAL_E2E_AWS_*`
  settings from `test/e2e/aws-setup.sh`.

### The data keys of an example

Values that differ per account are `${data.<key>}` placeholders. uptest
replaces them with the values in the data source file.
`cluster/test/datasource.sh` writes the keys it knows (the Infisical
organization and user, AWS, GitHub); add the others to that file as
`<key>: "<value>"` lines, or to the secret `UPTEST_DATASOURCE` for runs in CI.

To see which keys of an example the data source does not have yet:

```sh
file=examples/secretsync/cluster/v1beta1/secretsyncgithub.yaml
for key in $(grep -o '${data\.[a-z0-9_]*}' "$file" | sed 's/^${data\.//; s/}$//' | sort -u); do
  grep -q "^${key}:" .work/uptest-datasource.yaml || echo "missing: ${key}"
done
```

The keys fall into three groups:

- **Accounts of other services.** App connections, secret syncs, certificate
  syncs, integrations, secret rotations, dynamic secrets and PAM accounts need
  the credentials and IDs of the service they connect to, such as Azure, GCP,
  Cloudflare, Databricks, a PostgreSQL server or an LDAP directory. Use test
  accounts only: syncs and rotations write to them.
- **Infisical objects that must exist first.** Keys such as
  `infisical_aws_app_connection_id`, `infisical_ssh_app_connection_id`,
  `infisical_pam_account_id` or `infisical_certificate_sync_id` are IDs of
  objects in the Infisical organization that the example does not create.
  Create them in Infisical, or apply the example that creates them and copy
  the ID from its `status.atProvider.id`.
- **Values that must be real.** `infisical_user_email` must be a member of the
  organization, and `aws_account_id`, `github_repository` and similar keys
  must match the accounts and repositories the auth method trusts.

uptest leaves a placeholder whose key is not in the data source as it is, so
the example fails with the placeholder as the value instead of naming the
missing key.

### Run

Run one file at a time, so a failure points at one example. After the first
`make e2e`, the cluster and the provider stay deployed, and `make uptest`
runs the next file with the same settings:

```sh
mkdir -p .work && cluster/test/datasource.sh > .work/uptest-datasource.yaml
# add the keys of other accounts to .work/uptest-datasource.yaml
make e2e UPTEST_DATASOURCE_PATH=.work/uptest-datasource.yaml \
  UPTEST_EXAMPLE_LIST=examples/project/cluster/v1beta1/project.yaml
make uptest UPTEST_DATASOURCE_PATH=.work/uptest-datasource.yaml \
  UPTEST_EXAMPLE_LIST=examples/project/namespaced/v1beta1/project.yaml
```

uptest applies the example and waits until its objects are ready. It then
tests the import: it removes the status of the managed resources, restarts
the provider, and checks that each resource finds its object in Infisical
again, with the same ID. Last, it deletes everything. It does not test
updates.

In CI, comment `/test-examples="<file>"` on a pull request instead, with the
keys in the secret `UPTEST_DATASOURCE`.

### Known failures

- Examples whose data keys are not set fail. With the repository secrets of
  today, these are at least the GitHub app connection and secret sync, the
  AWS, JWT and OIDC auth methods, the load balancer certificate sync, the IAM
  user secret rotation, and every example of another service.

### When a run fails

- `kubectl get managed` lists the objects; `kubectl describe` on the one that
  is not ready shows the error of Infisical.
- uptest only deletes what it created when it gets to the delete step.
  Delete what is left with `kubectl delete -f <file>` (with the placeholders
  replaced), or in Infisical.
- Infisical keeps what syncs and rotations wrote to other services after they
  are deleted, for example the parameters of an AWS Parameter Store sync.
  Remove them in that service.

### Report

Record the result of each file (passed, failed with the error, or skipped
with the missing key) in a GitHub issue, so that failures become fixes to the
example or to the provider, and the plan line of a passed example can be set.

## Release

Packages are only published for a release tag. Merges to `main` never publish.

1. Create a release tag (for example `v0.2.0`): push it with
   `git tag v0.2.0 && git push origin v0.2.0`, or create a new GitHub release
   with a new tag.
2. The **Publish** workflow starts for the new tag, builds the tagged commit,
   and pushes it as that version to `ghcr.io/crossplane-contrib`, which
   Crossplane serves as `xpkg.crossplane.io/crossplane-contrib`. It cannot be
   started by hand.

The version is always the tag name. Publish fails, and pushes nothing, when the
tag is not `vMAJOR.MINOR.PATCH`, or when the version is already in the
registry. A published version is never overwritten: to fix a release, publish
a new version. `make publish` is turned off.
