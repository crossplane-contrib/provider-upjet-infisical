# Examples

Every managed resource kind has an example in both scopes:

- `examples/<group>/cluster/v1beta1/<kind>.yaml`: cluster scoped
  (`<group>.infisical.crossplane.io`).
- `examples/<group>/namespaced/v1beta1/<kind>.yaml`: namespaced
  (`<group>.infisical.m.crossplane.io`), in the namespace `default`.

`providerconfig/cluster/v1beta1/` and `providerconfig/namespaced/v1beta1/` show
how to configure the provider. `install.yaml` installs it.

Each file is self-contained: the first object is the kind the file is named
after, followed by the Infisical objects it needs (a `Project`, an `Identity`,
an app connection, ...) and a `Secret` with the credentials it needs. The
objects find each other through selectors on the label
`testing.upbound.io/example-name`. The namespaced example is the cluster
scoped one without the `namespace` of refs and selectors, because a
namespaced managed resource always refers to objects in its own namespace.

## Values to fill in

The examples use two kinds of substitution, which
[uptest](https://github.com/crossplane/uptest#injecting-dynamic-values-and-datasource)
fills in when it tests them. To apply an example by hand, replace them first:

- `${Rand.RFC1123Subdomain}`: a random suffix for names that must be unique in
  Infisical. uptest gives every occurrence its own value, so names that two
  objects must share, such as a project slug that has no selector, are fixed
  in the file. Change them if they are taken in your organization.
- `${data.<key>}`: a value from your account or environment, such as
  `infisical_org_id`, `aws_region` or `github_personal_access_token`. The key
  says what it holds.

The first line of the examples of the kinds that are tested end to end says
which Infisical plan the kind needs (see
[`test/e2e/README.md`](../test/e2e/README.md)). Comments at the top of a file
say what the example needs outside Infisical, such as permissions of the
credentials or a server that Infisical can reach.
