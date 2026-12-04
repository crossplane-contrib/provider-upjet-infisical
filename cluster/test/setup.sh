#!/usr/bin/env bash
set -aeuo pipefail

# uptest runs this script before it applies the examples. It creates the
# ProviderConfigs that the examples use by default:
#   - the ProviderConfig "default" for the cluster scoped examples,
#   - the ClusterProviderConfig "default" for the namespaced examples.
#
# Environment:
#   INFISICAL_HOST           the Infisical instance, for example https://app.infisical.com
#   INFISICAL_CLIENT_ID      the universal auth client ID and secret of a
#   INFISICAL_CLIENT_SECRET  machine identity. They win over
#                            UPTEST_CLOUD_CREDENTIALS, which other providers
#                            use for their own credentials.
#   UPTEST_CLOUD_CREDENTIALS otherwise, the credentials JSON of a ProviderConfig, such as
#                            {"auth":{"universal":{"client_id":"...","client_secret":"..."}}}.

echo "Running setup.sh"
NAMESPACE="${CROSSPLANE_NAMESPACE:-crossplane-system}"
: "${INFISICAL_HOST:?set INFISICAL_HOST to the Infisical instance the examples run against}"
if [[ -n "${INFISICAL_CLIENT_ID:-}" && -n "${INFISICAL_CLIENT_SECRET:-}" ]]; then
  CREDENTIALS="$(jq -cn --arg id "${INFISICAL_CLIENT_ID}" --arg secret "${INFISICAL_CLIENT_SECRET}" \
    '{auth:{universal:{client_id:$id,client_secret:$secret}}}')"
else
  CREDENTIALS="${UPTEST_CLOUD_CREDENTIALS:-}"
fi
if ! printf '%s' "${CREDENTIALS}" | jq -e '.auth | type == "object"' >/dev/null 2>&1; then
  echo "Set INFISICAL_CLIENT_ID and INFISICAL_CLIENT_SECRET, or UPTEST_CLOUD_CREDENTIALS to the credentials JSON of a ProviderConfig ({\"auth\":{...}})." >&2
  exit 1
fi

echo "Creating the credentials secret..."
${KUBECTL} -n "${NAMESPACE}" create secret generic provider-secret --from-literal=credentials="${CREDENTIALS}" --dry-run=client -o yaml | ${KUBECTL} apply -f -

echo "Waiting until provider is healthy..."
${KUBECTL} wait provider.pkg --all --for condition=Healthy --timeout 5m

echo "Waiting for all pods to come online..."
${KUBECTL} -n "${NAMESPACE}" wait --for=condition=Available deployment --all --timeout=5m

echo "Creating the default ProviderConfig and ClusterProviderConfig..."
cat <<EOF | ${KUBECTL} apply -f -
apiVersion: infisical.crossplane.io/v1beta1
kind: ProviderConfig
metadata:
  name: default
spec:
  host: ${INFISICAL_HOST}
  credentials:
    source: Secret
    secretRef:
      name: provider-secret
      namespace: ${NAMESPACE}
      key: credentials
---
apiVersion: infisical.m.crossplane.io/v1beta1
kind: ClusterProviderConfig
metadata:
  name: default
spec:
  host: ${INFISICAL_HOST}
  credentials:
    source: Secret
    secretRef:
      name: provider-secret
      namespace: ${NAMESPACE}
      key: credentials
EOF

${KUBECTL} wait provider.pkg --all --for condition=Healthy --timeout 5m
${KUBECTL} -n "${NAMESPACE}" wait --for=condition=Available deployment --all --timeout=5m
