#!/usr/bin/env bash
# End-to-end tests of provider-infisical. See test/e2e/README.md.
#
# Usage: test/e2e/run.sh install
#
#   install  Install the locally built provider, then test OIDC auth
#            (TestOIDCAuth and TestSelfHostedOIDC, when they are configured)
#            and run the lifecycle tests
#            of the kinds in objects_test.go, cluster scoped and namespaced
#            (TestLifecycle).
#
# The script creates a kind cluster, installs Crossplane CROSSPLANE_VERSION
# and the provider, runs the Go tests in this folder, and deletes everything
# it created, also in Infisical.

set -euo pipefail
# The AWS CLI prints the timestamps of SSM, Secrets Manager and ACM in the
# local time zone, and the cleanup compares them with a cutoff in UTC.
export TZ=UTC

SUITE="${1:-}"
case "${SUITE}" in
  install) ;;
  *) echo "usage: $0 install" >&2; exit 2 ;;
esac

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
CI="${GITHUB_ACTIONS:-false}"

# --- Settings ----------------------------------------------------------------

if [[ -n "${E2E_ENV_FILE:-}" ]]; then
  set -a
  # shellcheck disable=SC1090
  . "${E2E_ENV_FILE}"
  set +a
fi

REQUIRED_ENV=(
  CROSSPLANE_VERSION PROVIDER_IMAGE PROVIDER_XPKG
  INFISICAL_HOST INFISICAL_CLIENT_ID INFISICAL_CLIENT_SECRET INFISICAL_ORG_ID INFISICAL_USER_EMAIL
)
# Optional: without all of them, the GitHub secret sync is not tested.
OPTIONAL_GITHUB_ENV=(INFISICAL_GITHUB_CONNECTION_ID INFISICAL_GITHUB_REPO_OWNER INFISICAL_GITHUB_REPO_NAME)
missing=()
for name in "${REQUIRED_ENV[@]}"; do
  [[ -n "${!name:-}" ]] || missing+=("${name}")
done
if (( ${#missing[@]} > 0 )); then
  message="missing required environment variables: ${missing[*]}. See test/e2e/README.md."
  if [[ "${CI}" == "true" ]]; then
    echo "::error title=E2E tests not configured::${message}"
  fi
  echo "ERROR: ${message}" >&2
  exit 1
fi
missing_github=()
for name in "${OPTIONAL_GITHUB_ENV[@]}"; do
  [[ -n "${!name:-}" ]] || missing_github+=("${name}")
done
if (( ${#missing_github[@]} > 0 )); then
  message="${missing_github[*]} not set: the GitHub secret sync is not tested. See test/e2e/README.md."
  if [[ "${CI}" == "true" ]]; then
    echo "::warning title=E2E GitHub secret sync not tested::${message}"
  fi
  echo "WARNING: ${message}" >&2
fi
# Optional: without all of them, the AWS kinds are not tested. They need AWS
# resources; see test/e2e/README.md.
OPTIONAL_AWS_ENV=(INFISICAL_E2E_AWS_ACCESS_KEY_ID INFISICAL_E2E_AWS_SECRET_ACCESS_KEY INFISICAL_E2E_AWS_REGION INFISICAL_E2E_AWS_KMS_KEY_ID)
AWS_ENABLED=true
for name in "${OPTIONAL_AWS_ENV[@]}"; do
  [[ -n "${!name:-}" ]] || AWS_ENABLED=false
done
if [[ "${AWS_ENABLED}" != "true" ]]; then
  message="the INFISICAL_E2E_AWS_* settings are not all set: the AWS kinds are not tested. See test/e2e/README.md."
elif ! command -v aws >/dev/null 2>&1; then
  # run.sh creates the rotation users and deletes what the AWS kinds leave
  # with the AWS CLI. Unsetting a setting makes the Go tests skip the AWS
  # kinds too.
  AWS_ENABLED=false
  unset INFISICAL_E2E_AWS_ACCESS_KEY_ID
  message="the AWS CLI is not installed: the AWS kinds are not tested. See test/e2e/README.md."
fi
if [[ "${AWS_ENABLED}" != "true" ]]; then
  if [[ "${CI}" == "true" ]]; then
    echo "::warning title=E2E AWS kinds not tested::${message}"
  fi
  echo "WARNING: ${message}" >&2
fi
# Optional: TestSelfHostedOIDC tests OIDC auth with a projected service
# account token of the kind cluster. Infisical must fetch the keys of the
# issuer of the cluster, so run.sh publishes them in the public S3 bucket of
# test/e2e/oidc-issuer-setup.sh, which needs the AWS settings. The bucket name
# contains a hash of the AWS account ID, so that the logs do not show the ID.
SELF_HOSTED_OIDC_ENABLED=false
SELF_HOSTED_OIDC_BUCKET=""
SELF_HOSTED_OIDC_ISSUER=""
# Where the provider pod mounts the projected service account token.
SELF_HOSTED_OIDC_TOKEN_DIR="/var/run/secrets/infisical-self-hosted"
# Optional: OIDC auth is only tested in GitHub Actions, with a GitHub Actions
# OIDC token (the job needs the permission id-token: write), and when
# INFISICAL_OIDC_IDENTITY_ID is the ID of an identity whose OIDC auth trusts
# that token. See test/e2e/README.md.
OIDC_ENABLED=false
if [[ -n "${INFISICAL_OIDC_IDENTITY_ID:-}" && -n "${ACTIONS_ID_TOKEN_REQUEST_URL:-}" && -n "${ACTIONS_ID_TOKEN_REQUEST_TOKEN:-}" ]]; then
  OIDC_ENABLED=true
else
  message="INFISICAL_OIDC_IDENTITY_ID is not set, or there is no GitHub Actions OIDC token: OIDC auth is not tested. See test/e2e/README.md."
  if [[ "${CI}" == "true" ]]; then
    echo "::warning title=E2E OIDC auth not tested::${message}"
  fi
  echo "WARNING: ${message}" >&2
fi
# Optional: groups, secret approval policies, project templates and a fourth
# environment need a paid Infisical plan, and are only tested when this is "true".
if [[ "${INFISICAL_E2E_PAID_PLAN:-}" != "true" ]]; then
  message="INFISICAL_E2E_PAID_PLAN is not \"true\": the kinds that need a paid Infisical plan are not tested. See test/e2e/README.md."
  if [[ "${CI}" == "true" ]]; then
    echo "::warning title=E2E paid plan kinds not tested::${message}"
  fi
  echo "WARNING: ${message}" >&2
fi

KIND="${KIND:-kind}"
HELM="${HELM:-helm}"
KUBECTL="${KUBECTL:-kubectl}"
CROSSPLANE_CLI="${CROSSPLANE_CLI:-crossplane}"
GOTESTSUM_VERSION="${GOTESTSUM_VERSION:-v1.13.0}"

# Every run has its own ID, which is part of the names of the Infisical
# resources, so that runs in parallel do not collide.
export E2E_RUN_ID="${E2E_RUN_ID:-$(od -An -N4 -tx1 /dev/urandom | tr -d ' \n')}"
KIND_CLUSTER_NAME="${KIND_CLUSTER_NAME:-e2e-${SUITE}-${CROSSPLANE_VERSION//./-}}"
ARTIFACTS_DIR="${E2E_ARTIFACTS_DIR:-${ROOT_DIR}/_output/e2e/${SUITE}-${CROSSPLANE_VERSION}}"
mkdir -p "${ARTIFACTS_DIR}"
WORK_DIR="$(mktemp -d)"
# Every run uses its own kubeconfig and API discovery cache, so that runs in
# parallel never act on the wrong cluster or see the APIs of an old cluster.
export KUBECONFIG="${WORK_DIR}/kubeconfig"
export KUBECACHEDIR="${WORK_DIR}/kube-cache"

NS="crossplane-system"
# The namespace of the namespaced managed resources, their ProviderConfig and
# its credentials Secret. testNamespace in main_test.go has the same value.
TEST_NS="e2e"
PROVIDER_NAME="provider-infisical"
RUNTIME_CONFIG_NAME="e2e-runtime"
# The same fake digest as build/makelib/local.xpkg.mk. With the pull policy
# Never, Crossplane reads the package from its cache instead of a registry.
LOCAL_DIGEST="sha256:0000000000000000000000000000000000000000000000000000000000000000"
LOCAL_PACKAGE="xpkg.crossplane.internal/dev/${PROVIDER_NAME}@${LOCAL_DIGEST}"
RUN_SELECTOR="e2e.infisical.com/run=${E2E_RUN_ID}"
# The audience of the GitHub Actions OIDC token. The OIDC auth of the identity
# INFISICAL_OIDC_IDENTITY_ID must accept it.
OIDC_AUDIENCE="infisical"
# The Secret with the OIDC token. The provider pod mounts it at
# /var/run/secrets/infisical, where the provider reads the token from.
OIDC_TOKEN_SECRET="e2e-oidc-token"
OIDC_REFRESH_PID=""

# --- Output ------------------------------------------------------------------

log() { echo "[$(date +%H:%M:%S)] $*"; }
# The UTC time two hours ago, in the format of the AWS CLI (GNU and BSD date).
two_hours_ago() { date -u -d '-2 hours' +%Y-%m-%dT%H:%M:%S 2>/dev/null || date -u -v-2H +%Y-%m-%dT%H:%M:%S; }
group() { if [[ "${CI}" == "true" ]]; then echo "::group::$*"; else log "== $*"; fi; }
endgroup() { if [[ "${CI}" == "true" ]]; then echo "::endgroup::"; fi; }
fail() {
  if [[ "${CI}" == "true" ]]; then echo "::error title=E2E ${SUITE} (Crossplane ${CROSSPLANE_VERSION})::$*"; fi
  log "FAIL: $*"
  exit 1
}

# --- Cluster and provider ----------------------------------------------------

create_cluster() {
  group "Create the kind cluster ${KIND_CLUSTER_NAME}"
  "${KIND}" delete cluster --name "${KIND_CLUSTER_NAME}" >/dev/null 2>&1 || true
  local config_args=()
  if [[ "${SELF_HOSTED_OIDC_ENABLED}" == "true" ]]; then
    # The service account issuer of the cluster is the S3 prefix of the run.
    # Node images with kubeadm v1beta3 and v1beta4 take extraArgs in
    # different forms; kind applies the patch whose apiVersion matches.
    cat >"${WORK_DIR}/kind.yaml" <<EOF
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
kubeadmConfigPatches:
  - |
    apiVersion: kubeadm.k8s.io/v1beta3
    kind: ClusterConfiguration
    apiServer:
      extraArgs:
        service-account-issuer: ${SELF_HOSTED_OIDC_ISSUER}
        service-account-jwks-uri: ${SELF_HOSTED_OIDC_ISSUER}/openid/v1/jwks
  - |
    apiVersion: kubeadm.k8s.io/v1beta4
    kind: ClusterConfiguration
    apiServer:
      extraArgs:
        - name: service-account-issuer
          value: ${SELF_HOSTED_OIDC_ISSUER}
        - name: service-account-jwks-uri
          value: ${SELF_HOSTED_OIDC_ISSUER}/openid/v1/jwks
EOF
    config_args=(--config "${WORK_DIR}/kind.yaml")
  fi
  "${KIND}" create cluster --name "${KIND_CLUSTER_NAME}" --wait 120s ${config_args[@]+"${config_args[@]}"}
  endgroup
}

# --- Self-hosted OIDC --------------------------------------------------------

warn_self_hosted_oidc() {
  local message="$1: TestSelfHostedOIDC does not run. See test/e2e/README.md."
  if [[ "${CI}" == "true" ]]; then echo "::warning title=E2E self-hosted OIDC not tested::${message}"; fi
  log "WARNING: ${message}"
}

# Find the bucket of test/e2e/oidc-issuer-setup.sh, before the cluster is
# created with the issuer in it.
prepare_self_hosted_oidc() {
  if [[ "${AWS_ENABLED}" != "true" ]]; then
    warn_self_hosted_oidc "the INFISICAL_E2E_AWS_* settings are not all set"
    return 0
  fi
  local account
  if ! account="$(aws_e2e sts get-caller-identity --query Account --output text 2>/dev/null)"; then
    warn_self_hosted_oidc "cannot read the AWS account of the access key"
    return 0
  fi
  SELF_HOSTED_OIDC_BUCKET="infisical-e2e-oidc-$(printf '%s' "${account}" | shasum -a 256 | cut -c1-16)"
  if ! aws_e2e s3api head-bucket --bucket "${SELF_HOSTED_OIDC_BUCKET}" >/dev/null 2>&1; then
    warn_self_hosted_oidc "the issuer bucket does not exist or the access key cannot read it: run test/e2e/oidc-issuer-setup.sh ${INFISICAL_E2E_AWS_REGION}"
    SELF_HOSTED_OIDC_BUCKET=""
    return 0
  fi
  SELF_HOSTED_OIDC_ISSUER="https://${SELF_HOSTED_OIDC_BUCKET}.s3.${INFISICAL_E2E_AWS_REGION}.amazonaws.com/runs/${E2E_RUN_ID}"
  SELF_HOSTED_OIDC_ENABLED=true
  log "the service account issuer of the cluster is ${SELF_HOSTED_OIDC_ISSUER}"
}

# Copy the OIDC discovery document and the keys of the cluster to the S3
# prefix of the issuer. The API server writes jwks_uri from
# --service-account-jwks-uri, so the document is copied unchanged.
publish_self_hosted_oidc() {
  [[ "${SELF_HOSTED_OIDC_ENABLED}" == "true" ]] || return 0
  group "Publish the OIDC issuer of the cluster"
  local prefix="s3://${SELF_HOSTED_OIDC_BUCKET}/runs/${E2E_RUN_ID}"
  if ! "${KUBECTL}" get --raw /.well-known/openid-configuration >"${WORK_DIR}/openid-configuration" ||
    ! "${KUBECTL}" get --raw /openid/v1/jwks >"${WORK_DIR}/jwks" ||
    ! aws_e2e s3 cp --only-show-errors --content-type application/json "${WORK_DIR}/openid-configuration" "${prefix}/.well-known/openid-configuration" ||
    ! aws_e2e s3 cp --only-show-errors --content-type application/json "${WORK_DIR}/jwks" "${prefix}/openid/v1/jwks"; then
    SELF_HOSTED_OIDC_ENABLED=false
    warn_self_hosted_oidc "cannot publish the OIDC discovery document of the cluster"
  fi
  endgroup
}

# Delete the discovery document and the keys of the run. A lifecycle rule of
# the bucket deletes what a run leaves after a day.
unpublish_self_hosted_oidc() {
  [[ -n "${SELF_HOSTED_OIDC_ISSUER}" ]] || return 0
  aws_e2e s3 rm --only-show-errors --recursive "s3://${SELF_HOSTED_OIDC_BUCKET}/runs/${E2E_RUN_ID}/" ||
    log "WARNING: cannot delete the OIDC issuer of the run in S3; the lifecycle rule of the bucket deletes it after a day"
}

# Restart the provider with INFISICAL_OIDC_TOKEN_PATH set to the projected
# service account token, then run TestSelfHostedOIDC. Only the token path
# changes: the GitHub Actions token of TestOIDCAuth is no longer read.
run_self_hosted_oidc_test() {
  [[ "${SELF_HOSTED_OIDC_ENABLED}" == "true" ]] || return 0
  group "Restart the provider with the projected service account token"
  apply_runtime_config "${SELF_HOSTED_OIDC_TOKEN_DIR}/token"
  local deployment deadline=$((SECONDS + 300))
  # The Deployment is named after the provider revision. Only its pod
  # template has the label pkg.crossplane.io/provider.
  deployment="$("${KUBECTL}" -n "${NS}" get deployment \
    -o jsonpath="{range .items[?(@.spec.template.metadata.labels.pkg\.crossplane\.io/provider==\"${PROVIDER_NAME}\")]}{.metadata.name}{\"\n\"}{end}")"
  [[ -n "${deployment}" && "${deployment}" != *$'\n'* ]] || fail "cannot find the one Deployment of ${PROVIDER_NAME}: '${deployment}'"
  deployment="deployment/${deployment}"
  until grep -q -w INFISICAL_OIDC_TOKEN_PATH <<<"$("${KUBECTL}" -n "${NS}" get "${deployment}" -o jsonpath='{.spec.template.spec.containers[0].env[*].name}')"; do
    (( SECONDS < deadline )) || fail "Crossplane did not add INFISICAL_OIDC_TOKEN_PATH to ${deployment}"
    sleep 5
  done
  "${KUBECTL}" -n "${NS}" rollout status "${deployment}" --timeout=300s
  INFISICAL_E2E_PROVIDER_SERVICE_ACCOUNT="$("${KUBECTL}" -n "${NS}" get "${deployment}" -o jsonpath='{.spec.template.spec.serviceAccountName}')"
  export INFISICAL_E2E_PROVIDER_SERVICE_ACCOUNT INFISICAL_E2E_SELF_HOSTED_OIDC_ISSUER="${SELF_HOSTED_OIDC_ISSUER}"
  endgroup
  run_go_tests self-hosted-oidc '^TestSelfHostedOIDC$'
}

install_crossplane() {
  group "Install Crossplane ${CROSSPLANE_VERSION}"
  "${HELM}" repo add crossplane-stable https://charts.crossplane.io/stable --force-update >/dev/null
  "${HELM}" install crossplane crossplane-stable/crossplane --namespace "${NS}" --create-namespace \
    --version "${CROSSPLANE_VERSION}" --wait --timeout 5m
  endgroup
}

# Put the local package into the Crossplane package cache, the same way as
# build/makelib/local.xpkg.mk: a sidecar container shares the cache volume, and
# the package is copied in under both cache keys that Crossplane versions use.
load_local_package() {
  group "Load the local provider package and image"
  "${KUBECTL}" -n "${NS}" patch deployment/crossplane --type=json -p='[
    {"op":"add","path":"/spec/template/spec/containers/1","value":{"image":"alpine","name":"dev","command":["sleep","infinity"],"volumeMounts":[{"mountPath":"/tmp/cache","name":"package-cache"}]}},
    {"op":"add","path":"/spec/template/metadata/labels/patched","value":"true"}]'
  "${KUBECTL}" -n "${NS}" rollout status deployment/crossplane --timeout=180s

  local cache="${WORK_DIR}/cache" friendly pod
  mkdir -p "${cache}/xpkg.crossplane.internal/dev"
  "${CROSSPLANE_CLI}" xpkg extract --from-xpkg "${PROVIDER_XPKG}" -o "${cache}/xpkg.crossplane.internal/dev/${PROVIDER_NAME}@${LOCAL_DIGEST}.gz"
  friendly="$(printf '%.50s-%.12s' "xpkg.crossplane.internal/dev/${PROVIDER_NAME}" "${LOCAL_DIGEST}" | sed 's/[^a-z0-9]/-/g' | cut -c1-63 | sed 's/-*$//')"
  cp "${cache}/xpkg.crossplane.internal/dev/${PROVIDER_NAME}@${LOCAL_DIGEST}.gz" "${cache}/${friendly}.gz"
  pod="$("${KUBECTL}" -n "${NS}" get pod -l app=crossplane,patched=true --field-selector=status.phase=Running -o jsonpath='{.items[0].metadata.name}')"
  "${KUBECTL}" -n "${NS}" cp "${cache}" -c dev "${pod}:/tmp"
  "${KIND}" load docker-image "${PROVIDER_IMAGE}" --name "${KIND_CLUSTER_NAME}"

  apply_runtime_config
  endgroup
}

# --- OIDC auth ---------------------------------------------------------------

# Write a new GitHub Actions OIDC token into the Secret that the provider pod
# mounts.
write_oidc_token() {
  local token
  token="$(curl -sSf -H "Authorization: bearer ${ACTIONS_ID_TOKEN_REQUEST_TOKEN}" \
    "${ACTIONS_ID_TOKEN_REQUEST_URL}&audience=${OIDC_AUDIENCE}" | jq -r '.value')" || return 1
  [[ -n "${token}" && "${token}" != "null" ]] || return 1
  "${KUBECTL}" -n "${NS}" create secret generic "${OIDC_TOKEN_SECRET}" --from-literal=token="${token}" \
    --dry-run=client -o yaml | "${KUBECTL}" apply -f - >/dev/null
}

# A GitHub Actions OIDC token expires after a few minutes. Write a new one
# every minute in the background: the kubelet updates the mounted file, and
# the provider reads the file on every reconcile.
start_oidc_token_refresh() {
  [[ "${OIDC_ENABLED}" == "true" ]] || return 0
  group "Write the GitHub Actions OIDC token"
  write_oidc_token || fail "cannot get a GitHub Actions OIDC token"
  ( while sleep 60; do write_oidc_token || log "WARNING: cannot refresh the GitHub Actions OIDC token"; done ) &
  OIDC_REFRESH_PID=$!
  endgroup
}

# Apply the DeploymentRuntimeConfig of the provider. With an argument, the
# provider reads the OIDC token from that file instead of the default path.
apply_runtime_config() {
  local token_path_env=""
  if [[ -n "${1:-}" ]]; then
    token_path_env="              env:
                - name: INFISICAL_OIDC_TOKEN_PATH
                  value: $1"
  fi
  "${KUBECTL}" apply -f - <<EOF
apiVersion: pkg.crossplane.io/v1beta1
kind: DeploymentRuntimeConfig
metadata:
  name: ${RUNTIME_CONFIG_NAME}
spec:
  deploymentTemplate:
    spec:
      selector: {}
      template:
        spec:
          containers:
            - name: package-runtime
              image: ${PROVIDER_IMAGE}
              imagePullPolicy: Never
              args: ["--debug", "--poll=1m"]
              ports:
                - name: readyz
                  containerPort: 8081
                  protocol: TCP
              readinessProbe:
                httpGet:
                  scheme: HTTP
                  port: readyz
                  path: /readyz
${token_path_env}
              volumeMounts:
                - name: infisical-oidc-token
                  mountPath: /var/run/secrets/infisical
                  readOnly: true
                - name: infisical-self-hosted-token
                  mountPath: ${SELF_HOSTED_OIDC_TOKEN_DIR}
                  readOnly: true
          volumes:
            # Optional, so that the provider also starts without OIDC auth.
            - name: infisical-oidc-token
              secret:
                secretName: ${OIDC_TOKEN_SECRET}
                optional: true
            # The projected service account token of TestSelfHostedOIDC, as
            # in the "Self-hosted Crossplane" section of
            # docs/AUTHENTICATION.md.
            - name: infisical-self-hosted-token
              projected:
                sources:
                  - serviceAccountToken:
                      path: token
                      audience: infisical
                      expirationSeconds: 3600
EOF
}

install_local_provider() {
  group "Install the provider under test"
  "${KUBECTL}" apply -f - <<EOF
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: ${PROVIDER_NAME}
spec:
  package: ${LOCAL_PACKAGE}
  packagePullPolicy: Never
  runtimeConfigRef:
    name: ${RUNTIME_CONFIG_NAME}
EOF
  wait_provider "${LOCAL_PACKAGE}"
  endgroup
}

# Crossplane v1 sets a "Healthy" condition on a provider revision. Crossplane
# v2 sets "RevisionHealthy" and "RuntimeHealthy" instead.
revision_healthy() {
  local conds
  conds="$("${KUBECTL}" get providerrevision "$1" -o jsonpath='{range .status.conditions[*]}{.type}={.status}{"\n"}{end}' 2>/dev/null)"
  grep -E -q '^(Healthy|RevisionHealthy)=True$' <<<"${conds}" && ! grep -E -q 'Healthy=(False|Unknown)$' <<<"${conds}"
}

# Wait until the active revision runs the given package, and its pod is the
# only ready provider pod. Then the old provider no longer reconciles.
wait_provider() {
  local package="$1" deadline=$((SECONDS + 600)) rev="" pods others
  log "waiting for the provider revision of ${package}"
  while (( SECONDS < deadline )); do
    rev="$("${KUBECTL}" get providerrevision -l "pkg.crossplane.io/package=${PROVIDER_NAME}" \
      -o jsonpath='{range .items[?(@.spec.desiredState=="Active")]}{.metadata.name} {.spec.image}{"\n"}{end}' 2>/dev/null \
      | awk -v p="${package}" '$2 == p {print $1}')"
    if [[ -n "${rev}" ]] && revision_healthy "${rev}"; then
      pods="$("${KUBECTL}" -n "${NS}" get pods -l "pkg.crossplane.io/provider=${PROVIDER_NAME}" -o jsonpath='{range .items[*]}{.metadata.labels.pkg\.crossplane\.io/revision}{"\n"}{end}')"
      others="$(grep -v -x "${rev}" <<<"${pods}" || true)"
      if grep -q -x "${rev}" <<<"${pods}" && [[ -z "${others}" ]] \
        && "${KUBECTL}" -n "${NS}" wait pod -l "pkg.crossplane.io/revision=${rev}" --for=condition=Ready --timeout=5s >/dev/null 2>&1; then
        "${KUBECTL}" wait provider.pkg "${PROVIDER_NAME}" --for=condition=Healthy --timeout=120s >/dev/null || fail "the provider is not healthy"
        log "provider revision ${rev} is active and its pod is ready"
        return 0
      fi
    fi
    sleep 5
  done
  fail "the provider ${package} did not become ready"
}

create_provider_config() {
  group "Create the ProviderConfigs for ${INFISICAL_HOST}"
  local creds namespace
  creds="$(jq -cn --arg id "${INFISICAL_CLIENT_ID}" --arg secret "${INFISICAL_CLIENT_SECRET}" '{auth:{universal:{client_id:$id,client_secret:$secret}}}')"
  "${KUBECTL}" create namespace "${TEST_NS}" --dry-run=client -o yaml | "${KUBECTL}" apply -f - >/dev/null
  for namespace in "${NS}" "${TEST_NS}"; do
    "${KUBECTL}" -n "${namespace}" create secret generic e2e-provider-creds --from-literal=credentials="${creds}" \
      --dry-run=client -o yaml | "${KUBECTL}" apply -f - >/dev/null
  done
  # The cluster scoped managed resources use the cluster scoped ProviderConfig,
  # the namespaced ones the ProviderConfig in their namespace.
  "${KUBECTL}" apply -f - <<EOF
apiVersion: infisical.crossplane.io/v1beta1
kind: ProviderConfig
metadata:
  name: default
spec:
  host: ${INFISICAL_HOST}
  credentials:
    source: Secret
    secretRef:
      name: e2e-provider-creds
      namespace: ${NS}
      key: credentials
---
apiVersion: infisical.m.crossplane.io/v1beta1
kind: ProviderConfig
metadata:
  name: default
  namespace: ${TEST_NS}
spec:
  host: ${INFISICAL_HOST}
  credentials:
    source: Secret
    secretRef:
      name: e2e-provider-creds
      namespace: ${TEST_NS}
      key: credentials
EOF
  endgroup
}

# The cluster scoped ProviderConfigs "oidc" and "oidc-injected", and the
# ClusterProviderConfig "oidc-injected", log in with OIDC auth as the identity
# INFISICAL_OIDC_IDENTITY_ID: "oidc" names it in a Secret, "oidc-injected" in
# spec.identityID with credentials.source InjectedIdentity.
create_oidc_provider_config() {
  [[ "${OIDC_ENABLED}" == "true" ]] || return 0
  group "Create the OIDC ProviderConfigs"
  local creds
  creds="$(jq -cn --arg id "${INFISICAL_OIDC_IDENTITY_ID}" '{auth:{oidc:{identity_id:$id}}}')"
  "${KUBECTL}" -n "${NS}" create secret generic e2e-provider-creds-oidc --from-literal=credentials="${creds}" \
    --dry-run=client -o yaml | "${KUBECTL}" apply -f - >/dev/null
  "${KUBECTL}" apply -f - <<EOF
apiVersion: infisical.crossplane.io/v1beta1
kind: ProviderConfig
metadata:
  name: oidc
spec:
  host: ${INFISICAL_HOST}
  credentials:
    source: Secret
    secretRef:
      name: e2e-provider-creds-oidc
      namespace: ${NS}
      key: credentials
---
apiVersion: infisical.crossplane.io/v1beta1
kind: ProviderConfig
metadata:
  name: oidc-injected
spec:
  host: ${INFISICAL_HOST}
  identityID: ${INFISICAL_OIDC_IDENTITY_ID}
  credentials:
    source: InjectedIdentity
---
apiVersion: infisical.m.crossplane.io/v1beta1
kind: ClusterProviderConfig
metadata:
  name: oidc-injected
spec:
  host: ${INFISICAL_HOST}
  identityID: ${INFISICAL_OIDC_IDENTITY_ID}
  credentials:
    source: InjectedIdentity
EOF
  endgroup
}

# Start the servers that Infisical reaches through the gateway of the tests.
# The tests start the gateways themselves, with the token of their
# EnrollmentToken.
# A random value for a password of a server.
random_password() {
  od -An -N24 -tx1 /dev/urandom | tr -d ' \n'
}

# Start the servers of servers.yaml. Their passwords are random for each run:
# the servers read them from the Secret server-credentials, and so do the tests.
start_servers() {
  group "Start the servers of servers.yaml"
  "${KUBECTL}" create namespace e2e-servers >/dev/null
  "${KUBECTL}" -n e2e-servers create secret generic server-credentials \
    --from-literal=postgres-password="$(random_password)" \
    --from-literal=mongodb-password="$(random_password)" \
    --from-literal=ssh-password="$(random_password)" \
    --from-literal=vault-token="$(random_password)" >/dev/null
  "${KUBECTL}" apply -f "${ROOT_DIR}/test/e2e/servers.yaml" >/dev/null
  "${KUBECTL}" -n e2e-servers rollout status deployment --timeout=300s
  endgroup
}

# --- EC2 servers -------------------------------------------------------------
#
# The database, LDAP and LiteLLM kinds without a gateway need servers that
# Infisical Cloud reaches over the internet. run.sh starts one EC2 instance per
# run in the AWS account of INFISICAL_E2E_AWS_* (ec2-servers.sh), with the
# role infisical-provider-e2e-servers of test/e2e/aws-servers-setup.sh: in
# GitHub Actions with the OIDC token of the job, locally with the AWS
# credentials of the shell. The access key of the tests is never used, because
# Infisical gets it too. Without the role, these kinds are not tested.

SERVERS_ROLE_NAME="infisical-provider-e2e-servers"
SERVERS_PURPOSE="provider-infisical-e2e-servers"
SERVERS_INSTANCE_TYPE="t3.large"
SERVERS_INSTANCE_ID=""
SERVERS_ENV="${WORK_DIR}/servers-aws.env"

# aws_servers runs the AWS CLI with the temporary credentials of the role.
aws_servers() {
  # shellcheck disable=SC1090
  (set -a; source "${SERVERS_ENV}"; set +a
   env -u AWS_PROFILE -u AWS_DEFAULT_PROFILE AWS_PAGER="" AWS_REGION="${INFISICAL_E2E_AWS_REGION}" aws "$@")
}

# assume_servers_role writes the temporary credentials of the role to
# SERVERS_ENV. They last an hour, the longest a role assumed by another role
# (the AWS credentials of a local shell are often one) can last.
assume_servers_role() {
  local account role_arn credentials token key secret session
  account="$(aws_e2e sts get-caller-identity --query Account --output text)" || return 1
  role_arn="arn:aws:iam::${account}:role/${SERVERS_ROLE_NAME}"
  if [[ -n "${ACTIONS_ID_TOKEN_REQUEST_URL:-}" && -n "${ACTIONS_ID_TOKEN_REQUEST_TOKEN:-}" ]]; then
    token="$(curl -sSf -H "Authorization: bearer ${ACTIONS_ID_TOKEN_REQUEST_TOKEN}" \
      "${ACTIONS_ID_TOKEN_REQUEST_URL}&audience=sts.amazonaws.com" | jq -r .value)" || return 1
    credentials="$(env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY -u AWS_SESSION_TOKEN AWS_PAGER="" \
      aws sts assume-role-with-web-identity --role-arn "${role_arn}" --role-session-name "e2e-${E2E_RUN_ID}" \
      --web-identity-token "${token}" --duration-seconds 3600 \
      --query 'Credentials.[AccessKeyId,SecretAccessKey,SessionToken]' --output text)" || return 1
  else
    credentials="$(AWS_PAGER="" aws sts assume-role --role-arn "${role_arn}" --role-session-name "e2e-${E2E_RUN_ID}" \
      --duration-seconds 3600 --query 'Credentials.[AccessKeyId,SecretAccessKey,SessionToken]' --output text)" || return 1
  fi
  read -r key secret session <<<"${credentials}"
  printf 'AWS_ACCESS_KEY_ID=%s\nAWS_SECRET_ACCESS_KEY=%s\nAWS_SESSION_TOKEN=%s\n' "${key}" "${secret}" "${session}" >"${SERVERS_ENV}"
  chmod 600 "${SERVERS_ENV}"
}

# warn_ec2_servers says why the kinds that need the EC2 servers are not
# tested. A problem with the servers never fails the run: those kinds are
# skipped, and the other kinds are tested.
warn_ec2_servers() {
  local message="$1: the kinds that need the EC2 servers are not tested. See test/e2e/README.md."
  if [[ "${CI}" == "true" ]]; then echo "::warning title=E2E EC2 servers::${message}"; fi
  log "WARNING: ${message}"
}

# start_ec2_servers starts the instance. It runs before the cluster is
# created, so that the servers start while the cluster and the provider do.
start_ec2_servers() {
  [[ "${AWS_ENABLED}" == "true" ]] || return 0
  local image group stale user_data
  if ! assume_servers_role; then
    warn_ec2_servers "cannot assume the role ${SERVERS_ROLE_NAME}"
    return 0
  fi
  # Terminate the instances of runs that did not clean up, after two hours
  # (they also terminate themselves then).
  stale="$(aws_servers ec2 describe-instances \
    --filters "Name=tag:purpose,Values=${SERVERS_PURPOSE}" Name=instance-state-name,Values=pending,running \
    --query "Reservations[].Instances[?LaunchTime<'$(two_hours_ago)'].InstanceId" --output text)" || stale=""
  if [[ -n "${stale}" ]]; then
    # shellcheck disable=SC2086
    aws_servers ec2 terminate-instances --instance-ids ${stale} >/dev/null || true
  fi
  image="$(aws_servers ssm get-parameters --names /aws/service/ami-amazon-linux-latest/al2023-ami-kernel-default-x86_64 \
    --query 'Parameters[0].Value' --output text)" || image=""
  if [[ -z "${image}" || "${image}" == "None" ]]; then
    warn_ec2_servers "cannot find the Amazon Linux 2023 image in ${INFISICAL_E2E_AWS_REGION}"
    return 0
  fi
  group="$(aws_servers ec2 describe-security-groups --filters "Name=group-name,Values=${SERVERS_ROLE_NAME}" \
    --query 'SecurityGroups[0].GroupId' --output text)" || group=""
  if [[ -z "${group}" || "${group}" == "None" ]]; then
    warn_ec2_servers "the security group ${SERVERS_ROLE_NAME} does not exist in ${INFISICAL_E2E_AWS_REGION}: run test/e2e/aws-servers-setup.sh ${INFISICAL_E2E_AWS_REGION}"
    return 0
  fi
  # The password meets the rules of SQL Server: upper and lower case, digits
  # and a symbol.
  INFISICAL_E2E_SERVERS_PASSWORD="Aa1-$(random_password)"
  export INFISICAL_E2E_SERVERS_PASSWORD
  # GitHub replaces the password with *** wherever the job log shows it, also
  # in the LiteLLM key, which contains it.
  if [[ "${CI}" == "true" ]]; then echo "::add-mask::${INFISICAL_E2E_SERVERS_PASSWORD}"; fi
  user_data="${WORK_DIR}/ec2-servers.sh"
  sed "s/__PASSWORD__/${INFISICAL_E2E_SERVERS_PASSWORD}/" "${ROOT_DIR}/test/e2e/ec2-servers.sh" >"${user_data}"
  if ! SERVERS_INSTANCE_ID="$(aws_servers ec2 run-instances --image-id "${image}" --instance-type "${SERVERS_INSTANCE_TYPE}" \
    --security-group-ids "${group}" --associate-public-ip-address \
    --instance-initiated-shutdown-behavior terminate \
    --block-device-mappings 'DeviceName=/dev/xvda,Ebs={VolumeSize=30,VolumeType=gp3,DeleteOnTermination=true}' \
    --tag-specifications "ResourceType=instance,Tags=[{Key=purpose,Value=${SERVERS_PURPOSE}},{Key=run,Value=${E2E_RUN_ID}},{Key=Name,Value=infisical-e2e-${E2E_RUN_ID}}]" \
      "ResourceType=volume,Tags=[{Key=purpose,Value=${SERVERS_PURPOSE}},{Key=run,Value=${E2E_RUN_ID}}]" \
    --user-data "file://${user_data}" --query 'Instances[0].InstanceId' --output text)"; then
    SERVERS_INSTANCE_ID=""
    warn_ec2_servers "cannot start the EC2 instance"
    return 0
  fi
  log "started the EC2 instance ${SERVERS_INSTANCE_ID} for the servers"
}

# wait_ec2_servers waits until the servers answer, and exports their address.
# If they do not, it terminates the instance, and the tests skip the kinds
# that need them.
wait_ec2_servers() {
  [[ -n "${SERVERS_INSTANCE_ID}" ]] || return 0
  group "Wait for the EC2 servers"
  local host="" dns ip deadline=$(( $(date +%s) + 900 ))
  if aws_servers ec2 wait instance-running --instance-ids "${SERVERS_INSTANCE_ID}" && \
    read -r dns ip < <(aws_servers ec2 describe-instances --instance-ids "${SERVERS_INSTANCE_ID}" \
      --query 'Reservations[0].Instances[0].[PublicDnsName,PublicIpAddress]' --output text); then
    # The DNS name is empty when the VPC has no DNS hostnames.
    host="${dns}"
    [[ -n "${host}" && "${host}" != "None" ]] || host="${ip}"
  fi
  if [[ -z "${host}" || "${host}" == "None" ]]; then
    endgroup
    warn_ec2_servers "the EC2 instance ${SERVERS_INSTANCE_ID} does not run or has no public address"
    stop_ec2_servers
    return 0
  fi
  until curl -sf --max-time 5 "http://${host}:8080/" >/dev/null; do
    if (( $(date +%s) > deadline )); then
      endgroup
      warn_ec2_servers "the EC2 servers on ${host} are not ready after 15 minutes"
      stop_ec2_servers
      return 0
    fi
    sleep 10
  done
  export INFISICAL_E2E_SERVERS_HOST="${host}"
  log "the EC2 servers on ${host} are ready"
  endgroup
}

stop_ec2_servers() {
  [[ -n "${SERVERS_INSTANCE_ID}" ]] || return 0
  log "terminating the EC2 instance ${SERVERS_INSTANCE_ID}"
  aws_servers ec2 terminate-instances --instance-ids "${SERVERS_INSTANCE_ID}" >/dev/null || \
    log "WARNING: cannot terminate ${SERVERS_INSTANCE_ID}; it terminates itself two hours after it started"
  SERVERS_INSTANCE_ID=""
}

# --- Load balancer -------------------------------------------------------------
#
# The certificate sync to an AWS load balancer needs a load balancer with an
# HTTPS listener. run.sh creates an internal Application Load Balancer per
# run, with the role of the EC2 servers, and imports a self-signed
# certificate into ACM for the listener, which an HTTPS listener needs.
# Infisical only calls the AWS API for it: nothing connects to it.

LOAD_BALANCER_NAME="infisical-e2e-${E2E_RUN_ID}"
LOAD_BALANCER_ARN=""
LOAD_BALANCER_CERTIFICATE_ARN=""

# warn_load_balancer warns that the kinds that need the load balancer are not
# tested.
warn_load_balancer() {
  local message="cannot create the load balancer ${LOAD_BALANCER_NAME}: the kinds that need it are not tested. See test/e2e/README.md."
  if [[ "${CI}" == "true" ]]; then echo "::warning title=E2E load balancer::${message}"; fi
  log "WARNING: ${message}"
}

start_load_balancer() {
  [[ -s "${SERVERS_ENV}" ]] || return 0
  local key="${WORK_DIR}/load-balancer.key" certificate="${WORK_DIR}/load-balancer.crt" subnets group listener cutoff stale arn
  cutoff="$(two_hours_ago)"
  # Delete the load balancers of runs that did not clean up, after two hours,
  # and their certificates, which ACM only deletes once the load balancer is
  # gone: the certificates of the load balancers that this run deletes go in
  # a later run. The role only deletes certificates with the tag of the runs,
  # but it can also add that tag to others: use an AWS account for these
  # tests only (test/e2e/README.md).
  stale="$(aws_servers elbv2 describe-load-balancers \
    --query "LoadBalancers[?starts_with(LoadBalancerName, 'infisical-e2e-') && CreatedTime<'${cutoff}'].LoadBalancerArn" --output text)" || stale=""
  for arn in ${stale}; do
    [[ "${arn}" == "None" ]] || aws_servers elbv2 delete-load-balancer --load-balancer-arn "${arn}" || true
  done
  stale="$(aws_servers acm list-certificates \
    --query "CertificateSummaryList[?starts_with(DomainName, 'infisical-e2e-') && InUse==\`false\` && ImportedAt<'${cutoff}'].CertificateArn" --output text)" || stale=""
  for arn in ${stale}; do
    [[ "${arn}" == "None" ]] || aws_servers acm delete-certificate --certificate-arn "${arn}" 2>/dev/null || true
  done
  openssl req -x509 -newkey rsa:2048 -nodes -days 2 -subj "/CN=${LOAD_BALANCER_NAME}.example.com" \
    -keyout "${key}" -out "${certificate}" 2>/dev/null || { warn_load_balancer; return 0; }
  LOAD_BALANCER_CERTIFICATE_ARN="$(aws_servers acm import-certificate --certificate "fileb://${certificate}" --private-key "fileb://${key}" \
    --tags "Key=purpose,Value=${SERVERS_PURPOSE}" "Key=run,Value=${E2E_RUN_ID}" --query CertificateArn --output text)" || { warn_load_balancer; return 0; }
  rm -f "${key}"
  subnets="$(aws_servers ec2 describe-subnets --filters Name=default-for-az,Values=true --query 'Subnets[0:2].SubnetId' --output text)" || { warn_load_balancer; return 0; }
  group="$(aws_servers ec2 describe-security-groups --filters "Name=group-name,Values=${SERVERS_ROLE_NAME}" \
    --query 'SecurityGroups[0].GroupId' --output text)" || { warn_load_balancer; return 0; }
  # shellcheck disable=SC2086
  LOAD_BALANCER_ARN="$(aws_servers elbv2 create-load-balancer --name "${LOAD_BALANCER_NAME}" --type application --scheme internal \
    --subnets ${subnets} --security-groups "${group}" \
    --tags "Key=purpose,Value=${SERVERS_PURPOSE}" "Key=run,Value=${E2E_RUN_ID}" \
    --query 'LoadBalancers[0].LoadBalancerArn' --output text)" || { warn_load_balancer; return 0; }
  listener="$(aws_servers elbv2 create-listener --load-balancer-arn "${LOAD_BALANCER_ARN}" --protocol HTTPS --port 443 \
    --certificates "CertificateArn=${LOAD_BALANCER_CERTIFICATE_ARN}" \
    --default-actions 'Type=fixed-response,FixedResponseConfig={StatusCode=404}' \
    --query 'Listeners[0].ListenerArn' --output text)" || { warn_load_balancer; return 0; }
  export INFISICAL_E2E_AWS_LOAD_BALANCER_ARN="${LOAD_BALANCER_ARN}" INFISICAL_E2E_AWS_LISTENER_ARN="${listener}"
  log "created the load balancer ${LOAD_BALANCER_NAME}"
}

# stop_load_balancer deletes the load balancer, and then the certificates of
# the run, which ACM only deletes once no listener uses them.
stop_load_balancer() {
  if [[ -n "${LOAD_BALANCER_ARN}" ]]; then
    log "deleting the load balancer ${LOAD_BALANCER_NAME}"
    if ! { aws_servers elbv2 delete-load-balancer --load-balancer-arn "${LOAD_BALANCER_ARN}" && \
      aws_servers elbv2 wait load-balancers-deleted --load-balancer-arns "${LOAD_BALANCER_ARN}"; }; then
      # The listener still uses the certificate, so it cannot be deleted
      # either.
      log "WARNING: cannot delete the load balancer ${LOAD_BALANCER_NAME} and its certificate; the next run deletes them after two hours"
      return 0
    fi
  fi
  [[ -n "${LOAD_BALANCER_CERTIFICATE_ARN}" ]] || return 0
  local attempt
  for attempt in 1 2 3 4 5 6; do
    aws_servers acm delete-certificate --certificate-arn "${LOAD_BALANCER_CERTIFICATE_ARN}" 2>/dev/null && return 0
    sleep 10
  done
  log "WARNING: cannot delete the ACM certificate ${LOAD_BALANCER_CERTIFICATE_ARN} after ${attempt} attempts; the next run deletes it after two hours"
}

# set_aws_pam_role exports the ARN of the role of the PAM AWS IAM account,
# which test/e2e/aws-setup.sh creates. Without the role, AccountAwsIam is not
# tested.
set_aws_pam_role() {
  [[ "${AWS_ENABLED}" == "true" ]] || return 0
  local arn message
  # Only a role that the access key of the tests can read is used. A key of
  # an older aws-setup.sh cannot read it (AccessDenied): that script also did
  # not create the role.
  if ! arn="$(aws_e2e iam get-role --role-name infisical-provider-e2e-pam --query Role.Arn --output text 2>&1)"; then
    # Only the error code: the message names the account.
    message="cannot read the IAM role infisical-provider-e2e-pam $(grep -o -m1 '([A-Za-z]*)' <<<"${arn}" | head -n1 || true): PAM AccountAwsIam is not tested. Run test/e2e/aws-setup.sh."
    if [[ "${CI}" == "true" ]]; then echo "::warning title=E2E PAM AWS IAM::${message}"; fi
    log "WARNING: ${message}"
    return 0
  fi
  export INFISICAL_E2E_AWS_PAM_ROLE_ARN="${arn}"
}

# --- Tests -------------------------------------------------------------------

# Run Go tests. The name is the name of the result file. The subtests mostly
# wait for the provider, so -parallel does not follow the CPUs, which are 4 on
# the GitHub runners: there, the default parallelism made a run take more than
# an hour.
run_go_tests() {
  local name="$1" pattern="$2" format="testname"
  [[ "${CI}" == "true" ]] && format="github-actions"
  log "running ${pattern} (run ID ${E2E_RUN_ID})"
  (cd "${ROOT_DIR}" && go run "gotest.tools/gotestsum@${GOTESTSUM_VERSION}" \
    --format "${format}" \
    --jsonfile "${ARTIFACTS_DIR}/${name}.json" \
    --junitfile "${ARTIFACTS_DIR}/${name}.xml" \
    -- -tags e2e -count=1 -timeout "${3:-60m}" -parallel 16 -run "${pattern}" ./test/e2e/)
}

# Write a summary of the test results for the GitHub job page.
write_summary() {
  [[ -n "${GITHUB_STEP_SUMMARY:-}" ]] || return 0
  local files
  files="$(ls "${ARTIFACTS_DIR}"/*.json 2>/dev/null || true)"
  [[ -n "${files}" ]] || return 0
  # The last pass, fail or skip event of every test is its result.
  local results
  # shellcheck disable=SC2086
  results="$(cat ${files} | jq -r -s '
    map(select(.Test != null and (.Action == "pass" or .Action == "fail" or .Action == "skip")))
    | group_by(.Test) | map(last) | sort_by(.Test) | .[] | "\(.Action)\t\(.Test)"')"
  {
    echo "### E2E ${SUITE}, Crossplane ${CROSSPLANE_VERSION}"
    echo
    echo "| Passed | Failed | Skipped |"
    echo "|---|---|---|"
    echo "| $(grep -c '^pass' <<<"${results}" || true) | $(grep -c '^fail' <<<"${results}" || true) | $(grep -c '^skip' <<<"${results}" || true) |"
    if grep -q '^fail' <<<"${results}"; then
      echo
      echo "**Failed tests**"
      echo
      # shellcheck disable=SC2016
      grep '^fail' <<<"${results}" | cut -f2 | sed 's/^/- ❌ `/; s/$/`/'
    fi
    if grep -q '^skip' <<<"${results}"; then
      echo
      echo "<details><summary>Skipped tests</summary>"
      echo
      # shellcheck disable=SC2016
      grep '^skip' <<<"${results}" | cut -f2 | sed 's/^/- `/; s/$/`/'
      echo
      echo "</details>"
    fi
    echo
  } >> "${GITHUB_STEP_SUMMARY}"
}

# --- Cleanup -----------------------------------------------------------------

dump_diagnostics() {
  log "saving diagnostics to ${ARTIFACTS_DIR}"
  "${KUBECTL}" get pkg,pkgrev -o wide > "${ARTIFACTS_DIR}/packages.txt" 2>&1 || true
  "${KUBECTL}" get managed -A -o yaml > "${ARTIFACTS_DIR}/managed-resources.yaml" 2>&1 || true
  "${KUBECTL}" -n "${NS}" get pods -o wide > "${ARTIFACTS_DIR}/pods.txt" 2>&1 || true
  "${KUBECTL}" -n "${NS}" logs -l "pkg.crossplane.io/provider=${PROVIDER_NAME}" --tail=-1 --all-containers > "${ARTIFACTS_DIR}/provider.log" 2>&1 || true
  "${KUBECTL}" -n "${NS}" logs deployment/crossplane -c crossplane --tail=-1 > "${ARTIFACTS_DIR}/crossplane.log" 2>&1 || true
  "${KUBECTL}" get events -A --sort-by=.lastTimestamp > "${ARTIFACTS_DIR}/events.txt" 2>&1 || true
  # The servers of servers.yaml and the gateways of the tests.
  "${KUBECTL}" -n e2e-servers get pods -o wide > "${ARTIFACTS_DIR}/server-pods.txt" 2>&1 || true
  "${KUBECTL}" -n e2e-servers logs -l app --prefix --tail=-1 --all-containers --max-log-requests=10 > "${ARTIFACTS_DIR}/servers.log" 2>&1 || true
}

# Delete the objects that the tests left, so that nothing stays in Infisical:
# first the objects that reference others, then the parents. The cluster
# scoped objects are listed without a namespace, the namespaced ones in
# TEST_NS.
delete_leftovers() {
  local namespace_args all logins parents children remaining=""
  for namespace_args in "" "-n ${TEST_NS}"; do
    # shellcheck disable=SC2086
    all="$("${KUBECTL}" get managed ${namespace_args} -l "${RUN_SELECTOR}" -o name 2>/dev/null || true)"
    [[ -n "${all}" ]] || continue
    log "deleting the objects that the tests left ${namespace_args}"
    # The Projects of the login step of TestLifecycle log in with the
    # TokenAuthToken and the KubernetesAuth, the Project of the
    # organizationSlug test of TestOIDCAuth logs in to its SubOrganization,
    # and the Project of TestSelfHostedOIDC logs in with its OidcAuth.
    # Those are children: delete the Projects first, while they can still log
    # in.
    logins="$(grep -E '^project\.project\..*/(e2e-life-[a-z]+-(tok|k8s)|e2e-oidc-org|e2e-shoidc)-project$' <<<"${all}" || true)"
    # shellcheck disable=SC2086
    [[ -z "${logins}" ]] || "${KUBECTL}" delete ${namespace_args} ${logins} --wait=true --timeout=180s >/dev/null 2>&1 || true
    parents="$(grep -E '^(project\.project|identity\.identity|group\.group)\.' <<<"${all}" | grep -v -x -F "${logins:-none}" || true)"
    children="$(grep -E -v '^(project\.project|identity\.identity|group\.group)\.' <<<"${all}" || true)"
    # shellcheck disable=SC2086
    [[ -z "${children}" ]] || "${KUBECTL}" delete ${namespace_args} ${children} --wait=true --timeout=180s >/dev/null 2>&1 || true
    # shellcheck disable=SC2086
    [[ -z "${parents}" ]] || "${KUBECTL}" delete ${namespace_args} ${parents} --wait=true --timeout=180s >/dev/null 2>&1 || true
    # shellcheck disable=SC2086
    remaining+="$("${KUBECTL}" get managed ${namespace_args} -l "${RUN_SELECTOR}" -o name 2>/dev/null || true)"
  done
  if [[ -n "${remaining}" ]]; then
    local message
    message="some test objects were not deleted. Delete the Infisical resources with \"${E2E_RUN_ID}\" in their name by hand: $(tr '\n' ' ' <<<"${remaining}")"
    if [[ "${CI}" == "true" ]]; then echo "::warning title=E2E cleanup::${message}"; fi
    log "WARNING: ${message}"
  fi
}

# aws_e2e runs the AWS CLI with the access key of the tests, not with the AWS
# credentials of the shell.
aws_e2e() {
  env -u AWS_SESSION_TOKEN -u AWS_PROFILE -u AWS_DEFAULT_PROFILE AWS_PAGER="" \
    AWS_ACCESS_KEY_ID="${INFISICAL_E2E_AWS_ACCESS_KEY_ID}" \
    AWS_SECRET_ACCESS_KEY="${INFISICAL_E2E_AWS_SECRET_ACCESS_KEY}" \
    AWS_REGION="${INFISICAL_E2E_AWS_REGION}" \
    aws "$@"
}

# The IAM users whose access keys the secret rotations rotate: one per scope,
# because a user can only have two access keys, and one per run, so that runs
# in parallel never share a user. awsRotationUser in main_test.go returns the
# same names.
AWS_ROTATION_USERS=("infisical-e2e-rotation-${E2E_RUN_ID}-clus" "infisical-e2e-rotation-${E2E_RUN_ID}-name")
# The start of the names of the Secrets Manager secrets that the secret syncs
# write: infisical-e2e- and the prefix of TestLifecycle
# (testdata/secretsyncawssecretsmanager.yaml).
AWS_SECRET_PREFIX="infisical-e2e-e2e-life-"
# The domain of the certificate that the AwsCertificateManager sync writes to
# ACM (testdata/certmanagercertificate.yaml). Infisical tags it with
# InfisicalPkiSyncId; the tests write the IDs of the syncs of the run to
# E2E_ACM_SYNC_IDS_FILE.
CERTIFICATE_SYNC_DOMAIN="e2e.example.com"
# Every key type that ACM supports.
ACM_KEY_TYPES="RSA_1024,RSA_2048,RSA_3072,RSA_4096,EC_prime256v1,EC_secp384r1,EC_secp521r1"
export E2E_ACM_SYNC_IDS_FILE="${WORK_DIR}/acm-sync-ids"

# acm_sync_certificates prints the ARN and the InfisicalPkiSyncId tag of the
# certificates of CERTIFICATE_SYNC_DOMAIN that no listener uses. The
# argument is a JMESPath condition on the certificates, or `true`. Without
# --includes, ACM lists only RSA_1024 and RSA_2048 certificates, and the
# synced certificate is EC_prime256v1.
acm_sync_certificates() {
  local arn arns sync_id
  arns="$(aws_e2e acm list-certificates \
    --includes "keyTypes=${ACM_KEY_TYPES}" \
    --query "CertificateSummaryList[?DomainName=='${CERTIFICATE_SYNC_DOMAIN}' && InUse==\`false\` && $1].CertificateArn" --output text)" || return 1
  for arn in ${arns}; do
    [[ "${arn}" != "None" ]] || continue
    sync_id="$(aws_e2e acm list-tags-for-certificate --certificate-arn "${arn}" \
      --query "Tags[?Key=='InfisicalPkiSyncId'].Value | [0]" --output text)" || continue
    [[ -z "${sync_id}" || "${sync_id}" == "None" ]] || echo "${arn} ${sync_id}"
  done
}

create_aws_rotation_users() {
  [[ "${AWS_ENABLED}" == "true" ]] || return 0
  local user
  log "creating the IAM users of the secret rotations"
  for user in "${AWS_ROTATION_USERS[@]}"; do
    aws_e2e iam create-user --path /infisical-e2e/ --user-name "${user}" >/dev/null
  done
}

# Delete what the AWS kinds wrote to AWS. Infisical keeps it when they are
# deleted: the secret syncs leave the parameters and secrets they synced, and
# the secret rotations leave the access keys they created, which are deleted
# with the rotation users of the run. The names come from the AWS fixtures in
# testdata, with the set prefixes of TestLifecycle.
delete_aws_leftovers() {
  [[ "${AWS_ENABLED}" == "true" ]] || return 0
  local message
  log "deleting what the AWS kinds left in AWS"
  local failed=false prefix user name names secret secrets key keys
  for prefix in e2e-life-clus e2e-life-name; do
    names="$(aws_e2e ssm get-parameters-by-path --path "/infisical-e2e/${prefix}-${E2E_RUN_ID}/" --recursive --query 'Parameters[].Name' --output text)" || failed=true
    for name in ${names}; do
      [[ "${name}" == "None" ]] || aws_e2e ssm delete-parameter --name "${name}" || failed=true
    done
  done
  secrets="$(aws_e2e secretsmanager list-secrets --filters "Key=name,Values=${AWS_SECRET_PREFIX}" \
    --query "SecretList[?starts_with(Name, '${AWS_SECRET_PREFIX}') && contains(Name, '-${E2E_RUN_ID}-')].Name" --output text)" || failed=true
  for secret in ${secrets}; do
    [[ "${secret}" == "None" ]] || aws_e2e secretsmanager delete-secret --secret-id "${secret}" --force-delete-without-recovery >/dev/null || failed=true
  done
  # The certificate sync removes its certificate from ACM when it is deleted,
  # unless the run stopped before.
  if [[ -s "${E2E_ACM_SYNC_IDS_FILE}" ]]; then
    local arn sync_id certificates
    certificates="$(acm_sync_certificates "\`true\`")" || failed=true
    while read -r arn sync_id; do
      if [[ -z "${arn}" ]] || ! grep -qxF "${sync_id}" "${E2E_ACM_SYNC_IDS_FILE}"; then continue; fi
      aws_e2e acm delete-certificate --certificate-arn "${arn}" || failed=true
    done <<<"${certificates}"
  fi
  for user in "${AWS_ROTATION_USERS[@]}"; do
    # The user does not exist if the run stopped before it was created.
    aws_e2e iam get-user --user-name "${user}" >/dev/null 2>&1 || continue
    keys="$(aws_e2e iam list-access-keys --user-name "${user}" --query 'AccessKeyMetadata[].AccessKeyId' --output text)" || failed=true
    for key in ${keys}; do
      [[ "${key}" == "None" ]] || aws_e2e iam delete-access-key --user-name "${user}" --access-key-id "${key}" || failed=true
    done
    aws_e2e iam delete-user --user-name "${user}" || failed=true
  done
  if [[ "${failed}" == "true" ]]; then
    message="some AWS resources of the run were not deleted: delete the SSM parameters under /infisical-e2e/ and the Secrets Manager secrets with \"${E2E_RUN_ID}\" in their name, and the IAM users ${AWS_ROTATION_USERS[*]} with their access keys, and the ACM certificates of ${CERTIFICATE_SYNC_DOMAIN} with the tag InfisicalPkiSyncId of the run's certificate sync, by hand"
    if [[ "${CI}" == "true" ]]; then echo "::warning title=E2E AWS cleanup::${message}"; fi
    log "WARNING: ${message}"
  fi
}

# Delete what runs that did not clean up left in AWS more than two hours ago.
# GitHub kills a cancelled job about ten seconds after it cancels it, which is
# too soon for cleanup, and a runner can also die. No run takes two hours (the
# workflow stops the tests after 100 minutes), so this never deletes what a
# run in progress uses. It only deletes what the fixtures name, and a failure
# only warns. The access key of the tests needs iam:ListUsers,
# ssm:DescribeParameters, secretsmanager:ListSecrets, acm:ListCertificates
# and acm:ListTagsForCertificate (aws-setup.sh).
delete_stale_aws_leftovers() {
  [[ "${AWS_ENABLED}" == "true" ]] || return 0
  local before user users key keys name names secret secrets
  before="$(two_hours_ago)"
  users="$(aws_e2e iam list-users --path-prefix /infisical-e2e/ \
    --query "Users[?starts_with(UserName, 'infisical-e2e-rotation-') && CreateDate<'${before}'].UserName" --output text)" || \
    { warn_stale "cannot list the IAM users under /infisical-e2e/"; users=""; }
  for user in ${users}; do
    [[ "${user}" != "None" ]] || continue
    log "deleting the IAM user ${user} of an earlier run"
    keys="$(aws_e2e iam list-access-keys --user-name "${user}" --query 'AccessKeyMetadata[].AccessKeyId' --output text)" || keys=""
    for key in ${keys}; do
      [[ "${key}" == "None" ]] || aws_e2e iam delete-access-key --user-name "${user}" --access-key-id "${key}" || true
    done
    aws_e2e iam delete-user --user-name "${user}" || warn_stale "cannot delete the IAM user ${user}"
  done
  names="$(aws_e2e ssm describe-parameters --parameter-filters "Key=Name,Option=BeginsWith,Values=/infisical-e2e/e2e-life-" \
    --query "Parameters[?LastModifiedDate<'${before}'].Name" --output text)" || \
    { warn_stale "cannot list the SSM parameters under /infisical-e2e/e2e-life-"; names=""; }
  for name in ${names}; do
    [[ "${name}" != "None" ]] || continue
    log "deleting the SSM parameter ${name} of an earlier run"
    aws_e2e ssm delete-parameter --name "${name}" || warn_stale "cannot delete the SSM parameter ${name}"
  done
  # The name filter of Secrets Manager ignores case, starts_with does not.
  secrets="$(aws_e2e secretsmanager list-secrets --filters "Key=name,Values=${AWS_SECRET_PREFIX}" \
    --query "SecretList[?starts_with(Name, '${AWS_SECRET_PREFIX}') && CreatedDate<'${before}'].Name" --output text)" || \
    { warn_stale "cannot list the Secrets Manager secrets ${AWS_SECRET_PREFIX}*"; secrets=""; }
  for secret in ${secrets}; do
    [[ "${secret}" != "None" ]] || continue
    log "deleting the Secrets Manager secret ${secret} of an earlier run"
    aws_e2e secretsmanager delete-secret --secret-id "${secret}" --force-delete-without-recovery >/dev/null || \
      warn_stale "cannot delete the Secrets Manager secret ${secret}"
  done
  local arn sync_id certificates
  certificates="$(acm_sync_certificates "ImportedAt<'${before}'")" || \
    { warn_stale "cannot list the ACM certificates of ${CERTIFICATE_SYNC_DOMAIN}"; certificates=""; }
  while read -r arn sync_id; do
    [[ -n "${arn}" ]] || continue
    log "deleting the ACM certificate ${arn} of the certificate sync ${sync_id} of an earlier run"
    aws_e2e acm delete-certificate --certificate-arn "${arn}" || warn_stale "cannot delete the ACM certificate ${arn}"
  done <<<"${certificates}"
}

warn_stale() {
  local message="$1: what earlier runs left in AWS stays. See test/e2e/README.md."
  if [[ "${CI}" == "true" ]]; then echo "::warning title=E2E AWS cleanup::${message}"; fi
  log "WARNING: ${message}"
}

# --- SSO lock ------------------------------------------------------------------
#
# The OIDC configuration and the SSO settings exist once per organization, so
# runs in parallel (the jobs of a workflow, other pull requests, local runs)
# would change the same settings. TestSSO only runs while the run holds the
# SSO lock: the SSM parameter /infisical-e2e/locks/sso, which PutParameter
# only creates when it does not exist. Its value is the run ID and the time
# the run took it. TestSSO stops after SSO_TEST_TIMEOUT, and the cleanup can
# take a few more minutes (diagnostics, delete_leftovers) before it releases
# the lock, so a lock older than SSO_LOCK_STALE belongs to a run that stopped
# without releasing it (GitHub kills a cancelled job ten seconds after it
# cancels it), and is taken over.
# That is shorter than SSO_LOCK_WAIT, so a run that waits takes over a stale
# lock instead of giving up. Of the runs that find the same stale lock, only
# the one that creates the takeover parameter SSO_LOCK-takeover-<run ID>
# deletes it. The lock needs the access key of the AWS settings; without it,
# TestSSO does not run.

SSO_LOCK="/infisical-e2e/locks/sso"
SSO_LOCK_HELD=false
SSO_TEST_TIMEOUT=10m
SSO_LOCK_STALE=1200
SSO_LOCK_WAIT=1500

warn_sso() {
  local message="$1: TestSSO does not run. See test/e2e/README.md."
  if [[ "${CI}" == "true" ]]; then echo "::warning title=E2E SSO::${message}"; fi
  log "WARNING: ${message}"
}

acquire_sso_lock() {
  local deadline=$(( $(date +%s) + SSO_LOCK_WAIT )) output value since holder name names
  if [[ "${AWS_ENABLED}" != "true" ]]; then
    warn_sso "the SSO lock needs the AWS settings"
    return 1
  fi
  # Every SSO kind needs a paid plan: without one, TestSSO would only skip.
  if [[ "${INFISICAL_E2E_PAID_PLAN:-}" != "true" ]]; then
    log "INFISICAL_E2E_PAID_PLAN is not \"true\": TestSSO does not run, the SSO kinds need a paid plan"
    return 1
  fi
  # The takeover parameters of earlier runs.
  names="$(aws_e2e ssm describe-parameters --parameter-filters "Key=Name,Option=BeginsWith,Values=${SSO_LOCK}-takeover-" \
    --query "Parameters[?LastModifiedDate<'$(two_hours_ago)'].Name" --output text 2>/dev/null)" || names=""
  for name in ${names}; do
    [[ "${name}" == "None" ]] || aws_e2e ssm delete-parameter --name "${name}" >/dev/null 2>&1 || true
  done
  until output="$(aws_e2e ssm put-parameter --name "${SSO_LOCK}" --type String --value "${E2E_RUN_ID} $(date +%s)" 2>&1)"; do
    if [[ "${output}" != *ParameterAlreadyExists* ]]; then
      warn_sso "cannot create the SSO lock ${SSO_LOCK} $(grep -o -m1 '([A-Za-z]*)' <<<"${output}" | head -n1 || true)"
      return 1
    fi
    value="$(aws_e2e ssm get-parameters --names "${SSO_LOCK}" --query 'Parameters[0].Value' --output text 2>/dev/null || true)"
    holder="${value%% *}" since="${value#* }"
    if [[ "${since}" =~ ^[0-9]+$ ]] && (( $(date +%s) - since > SSO_LOCK_STALE )); then
      if aws_e2e ssm put-parameter --name "${SSO_LOCK}-takeover-${holder}" --type String --value "${E2E_RUN_ID}" >/dev/null 2>&1; then
        log "taking over the SSO lock of run ${holder}, which is older than $(( SSO_LOCK_STALE / 60 )) minutes"
        aws_e2e ssm delete-parameter --name "${SSO_LOCK}" >/dev/null 2>&1 || true
        continue
      fi
    fi
    if (( $(date +%s) > deadline )); then
      warn_sso "run ${holder} holds the SSO lock for more than $(( SSO_LOCK_WAIT / 60 )) minutes"
      return 1
    fi
    log "waiting for the SSO lock, which run ${holder} holds"
    sleep 20
  done
  SSO_LOCK_HELD=true
  log "took the SSO lock"
}

release_sso_lock() {
  [[ "${SSO_LOCK_HELD}" == "true" ]] || return 0
  local value
  value="$(aws_e2e ssm get-parameters --names "${SSO_LOCK}" --query 'Parameters[0].Value' --output text 2>/dev/null || true)"
  # Only release the lock of this run: another run took it over if it is
  # not ours anymore.
  if [[ "${value%% *}" == "${E2E_RUN_ID}" ]]; then
    aws_e2e ssm delete-parameter --name "${SSO_LOCK}" >/dev/null 2>&1 || \
      log "WARNING: cannot release the SSO lock ${SSO_LOCK}; the next run takes it over after $(( SSO_LOCK_STALE / 60 )) minutes"
  fi
  SSO_LOCK_HELD=false
}

cleanup() {
  local code=$?
  set +e
  [[ -z "${OIDC_REFRESH_PID}" ]] || kill "${OIDC_REFRESH_PID}" 2>/dev/null
  if [[ -s "${KUBECONFIG}" ]]; then
    (( code == 0 )) || dump_diagnostics
    delete_leftovers
  fi
  release_sso_lock
  # The temporary credentials of the servers role can expire during a long
  # run: get new ones before the role cleans up.
  if [[ -n "${SERVERS_INSTANCE_ID}" ]] && ! assume_servers_role; then
    log "WARNING: cannot assume the role ${SERVERS_ROLE_NAME} again for the cleanup"
  fi
  delete_aws_leftovers
  stop_load_balancer
  unpublish_self_hosted_oidc
  stop_ec2_servers
  write_summary
  if [[ "${KEEP_CLUSTER:-false}" != "true" ]]; then
    "${KIND}" delete cluster --name "${KIND_CLUSTER_NAME}" >/dev/null 2>&1
  fi
  rm -rf "${WORK_DIR}"
  exit "${code}"
}
trap cleanup EXIT

# --- Main --------------------------------------------------------------------

log "E2E ${SUITE} suite, Crossplane ${CROSSPLANE_VERSION}, run ID ${E2E_RUN_ID}"
start_ec2_servers
delete_stale_aws_leftovers
start_load_balancer
set_aws_pam_role
prepare_self_hosted_oidc
create_cluster
publish_self_hosted_oidc
install_crossplane
load_local_package
start_oidc_token_refresh
install_local_provider
create_provider_config
start_servers
wait_ec2_servers
create_aws_rotation_users
create_oidc_provider_config
if [[ "${OIDC_ENABLED}" == "true" ]]; then
  run_go_tests oidc '^TestOIDCAuth$'
fi
run_self_hosted_oidc_test
run_go_tests install '^TestLifecycle$'
if acquire_sso_lock; then
  INFISICAL_E2E_SSO_LOCKED=true run_go_tests sso '^TestSSO$' "${SSO_TEST_TIMEOUT}"
  release_sso_lock
fi
log "PASS"
