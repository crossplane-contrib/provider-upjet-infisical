# Migrate from Infisical/provider-infisical

This guide moves managed resources from
`xpkg.upbound.io/infisical-inc/provider-infisical` to
`xpkg.upbound.io/crossplane-contrib/provider-infisical` without
deleting or recreating anything in Infisical. The new managed resources adopt
the existing Infisical objects through their `crossplane.io/external-name`
annotation.

## What changes

| | Infisical package | This package |
|---|---|---|
| Package | `xpkg.upbound.io/infisical-inc/provider-infisical` | `xpkg.upbound.io/crossplane-contrib/provider-infisical` (or `xpkg.crossplane.io/crossplane-contrib/provider-infisical`) |
| Managed resource groups | `<group>.crossplane.infisical.com` | `<group>.infisical.crossplane.io` (cluster scoped), `<group>.infisical.m.crossplane.io` (namespaced) |
| Managed resource versions | `v1alpha1`, `v1alpha2` | `v1beta1` |
| ProviderConfig | `crossplane.infisical.com/v1beta1` | `infisical.crossplane.io/v1beta1` |

The `spec` of every kind is the same as in `v1alpha2` of the Infisical
package, and the external names are the same, with these exceptions:

- `SecretValidationRuleStaticSecrets` moves from the group
  `secretvalidationrule` to the group `secret`, next to the other secret
  validation rules.
- `KubernetesAuth`: the token reviewer JWT is sensitive since Terraform
  provider 0.20.14, so `spec.forProvider.tokenReviewerJwt` is replaced by
  `spec.forProvider.tokenReviewerJwtSecretRef`, which points to a key of a
  Kubernetes Secret.
- `SecretSyncAwsSecretsManager` gains `connectionIdRef` and
  `connectionIdSelector`. `connectionId` still works.

The `ProviderConfig` spec and the credentials Secret are unchanged.

Both packages have different API groups, so they can be installed side by
side during the migration.

## Steps

The steps use `kubectl` and [`yq`](https://github.com/mikefarah/yq) v4.

1. **Install this provider** next to the Infisical one. The Infisical
   installation instructions name the `Provider` object `provider-infisical`,
   so name this one `crossplane-contrib-provider-infisical`. That is also the
   name Crossplane gives it when it installs the package as a dependency of a
   Configuration:

   ```yaml
   apiVersion: pkg.crossplane.io/v1
   kind: Provider
   metadata:
     name: crossplane-contrib-provider-infisical
   spec:
     package: xpkg.upbound.io/crossplane-contrib/provider-infisical:v0.1.0
   ```

2. **Create the ProviderConfigs** in the new group. Copy each ProviderConfig
   and change only its `apiVersion`:

   ```sh
   kubectl get providerconfigs.crossplane.infisical.com -o yaml \
     | yq '.items[] |= (.apiVersion = "infisical.crossplane.io/v1beta1"
         | del(.status, .metadata.uid, .metadata.resourceVersion,
               .metadata.creationTimestamp, .metadata.generation,
               .metadata.managedFields, .metadata.finalizers))' \
     > providerconfigs.yaml
   kubectl apply -f providerconfigs.yaml
   ```

3. **Export the managed resources** as `v1alpha2`, rewritten for this
   provider. Kubernetes converts `v1alpha1` objects to `v1alpha2` on read, so
   this also covers resources created as `v1alpha1`:

   ```sh
   for crd in $(kubectl get crd -o name | sed 's#.*/##' \
       | grep '\.crossplane\.infisical\.com$' \
       | grep -v -e '^providerconfigs\.' -e '^providerconfigusages\.'); do
     kubectl get "${crd%%.*}.v1alpha2.${crd#*.}" -o yaml
   done | yq ea '[.items[]] | {"apiVersion": "v1", "kind": "List", "items": .}
     | .items[] |= (
         .apiVersion |= (
           sub("^secretvalidationrule\.crossplane\.infisical\.com/"; "secret.crossplane.infisical.com/")
           | sub("\.crossplane\.infisical\.com/v1alpha2$"; ".infisical.crossplane.io/v1beta1"))
         | del(.status, .metadata.uid, .metadata.resourceVersion,
               .metadata.creationTimestamp, .metadata.generation,
               .metadata.managedFields, .metadata.finalizers,
               .metadata.annotations["kubectl.kubernetes.io/last-applied-configuration"]))' \
     > managed.yaml
   ```

   Check that every object in `managed.yaml` has a
   `crossplane.io/external-name` annotation. An object without one would be
   created again in Infisical instead of adopted.

4. **Move the KubernetesAuth JWTs to Secrets.** For each `KubernetesAuth` in
   `managed.yaml` that sets `tokenReviewerJwt`, create a Secret with the JWT
   and replace the field with a reference to it:

   ```yaml
   tokenReviewerJwtSecretRef:
     name: kubernetes-auth-jwt
     namespace: crossplane-system
     key: token
   ```

5. **Stop the Infisical provider from deleting or changing anything.** Set
   every old managed resource to orphan its Infisical object, and pause it:

   ```sh
   for crd in $(kubectl get crd -o name | sed 's#.*/##' \
       | grep '\.crossplane\.infisical\.com$' \
       | grep -v -e '^providerconfigs\.' -e '^providerconfigusages\.'); do
     for name in $(kubectl get "$crd" -o name); do
       kubectl patch "$name" --type merge -p '{"spec":{"deletionPolicy":"Orphan"}}'
       kubectl annotate "$name" crossplane.io/paused=true --overwrite
     done
   done
   ```

6. **Create the new managed resources:**

   ```sh
   kubectl apply -f managed.yaml
   ```

   Wait until all of them are `Synced` and `Ready`:

   ```sh
   kubectl get managed
   ```

   A new managed resource that is not `Synced` still has its old
   counterpart, so nothing is lost. Fix it, or delete the new one and remove
   the `crossplane.io/paused` annotation from the old one to go back.

7. **Remove the old managed resources and the Infisical provider.** The old
   managed resources orphan their Infisical objects, so deleting them leaves
   Infisical unchanged:

   ```sh
   for crd in $(kubectl get crd -o name | sed 's#.*/##' \
       | grep '\.crossplane\.infisical\.com$' \
       | grep -v -e '^providerconfigs\.' -e '^providerconfigusages\.'); do
     kubectl delete "$crd" --all
   done
   kubectl delete providerconfigs.crossplane.infisical.com --all
   kubectl delete providers.pkg.crossplane.io <name of the Infisical provider>
   ```

8. **Update the manifests in Git**, Compositions and Helm charts the same
   way as in step 3, so that the next sync does not recreate the old kinds.

## Namespaced managed resources

The Infisical package has only cluster scoped managed resources. To move a
managed resource into a namespace, change its group from
`<group>.infisical.crossplane.io` to `<group>.infisical.m.crossplane.io`, set
`metadata.namespace`, and reference a `ProviderConfig` in the same namespace
or a `ClusterProviderConfig` (see the [README](../README.md#namespaced-managed-resources)).
Secret references of a namespaced managed resource point to Secrets in its
own namespace.
