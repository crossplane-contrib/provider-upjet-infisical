#!/usr/bin/env bash
set -euo pipefail

# Writes the uptest data source to stdout: the values that the examples
# reference as ${data.<key>}. The keys below come from the settings of the
# e2e tests (see test/e2e/README.md); unset settings are left out.
# UPTEST_DATASOURCE adds further keys, as YAML lines "<key>: <value>", for
# the examples that need other accounts, such as github_personal_access_token.
#
# Usage: cluster/test/datasource.sh > .work/uptest-datasource.yaml

emit() {
  local key="$1" value="${2:-}"
  [[ -n "${value}" ]] || return 0
  # A JSON string is a valid YAML double quoted scalar.
  printf '%s: %s\n' "${key}" "$(jq -n --arg value "${value}" '$value')"
}

emit infisical_org_id "${INFISICAL_ORG_ID:-}"
emit infisical_user_email "${INFISICAL_USER_EMAIL:-}"
emit infisical_github_connection_id "${INFISICAL_GITHUB_CONNECTION_ID:-}"
emit github_repository_owner "${INFISICAL_GITHUB_REPO_OWNER:-}"
emit github_repository_name "${INFISICAL_GITHUB_REPO_NAME:-}"
emit aws_access_key_id "${INFISICAL_E2E_AWS_ACCESS_KEY_ID:-}"
emit aws_secret_access_key "${INFISICAL_E2E_AWS_SECRET_ACCESS_KEY:-}"
emit aws_region "${INFISICAL_E2E_AWS_REGION:-}"
emit aws_kms_key_id "${INFISICAL_E2E_AWS_KMS_KEY_ID:-}"

if [[ -n "${UPTEST_DATASOURCE:-}" ]]; then
  printf '%s\n' "${UPTEST_DATASOURCE}"
fi
