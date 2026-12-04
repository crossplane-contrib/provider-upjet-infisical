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
on a branch per release, such as `xpprovider-0.20.14`, and declares the fully
qualified module path
`github.com/humoflife/terraform-provider-infisical` (upstream declares
`terraform-provider-infisical`, which makes `go mod verify` fail with
`missing ziphash`). The fork tags are named after the release they are based
on, for example `v0.20.14-xp.1`. Fixes of the fork go onto the same branch and
get the next tag, such as `v0.20.14-xp.2`.

1. Set `TERRAFORM_PROVIDER_VERSION` in the `Makefile`. `make generate` takes
   the schema and the docs from this release.
2. In the fork, create the branch `xpprovider-<version>` from the release
   tag, cherry-pick the commit that adds `xpprovider`, rewrite the module path
   to `github.com/humoflife/terraform-provider-infisical` in `go.mod` and all
   imports, run `gofmt -w`, tag it `v<version>-xp.1`, and require that tag in
   `go.mod`
   (`go get github.com/humoflife/terraform-provider-infisical@<tag>`). Then run
   `go mod tidy`.
3. Run `make generate`.
4. Look at the changes in `package/crds/`. If a field of an existing kind is
   removed or changes its type, that is a breaking change for users.

## Upjet fixes that are not released

`go.mod` replaces `github.com/crossplane/upjet/v2` with a commit of the fork
`github.com/humoflife/upjet` while a fix that the provider needs is merged in
upjet but not released. The replace pins the commit through its
pseudo-version, so a later push to the fork's branch changes nothing.

The current replace points at the branch `backport-782-to-release-2.5`:
upjet v2.5.1 with the fix of
[crossplane/upjet#782](https://github.com/crossplane/upjet/pull/782),
backported in [crossplane/upjet#832](https://github.com/crossplane/upjet/pull/832).
Without it, a reconcile that starts while an async create finishes can
overwrite the state of the new resource, which is then created a second time
or keeps the placeholder ID.

When an upjet release has the fix, require that release
(`go get github.com/crossplane/upjet/v2@<tag>`), remove the replace and its
comment (`go mod edit -dropreplace github.com/crossplane/upjet/v2`), and run
`go mod tidy`.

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
