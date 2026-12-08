#!/usr/bin/env bash
# Creates the AWS resources that the e2e tests of the AWS kinds need, and
# prints the INFISICAL_E2E_AWS_* settings for them. See test/e2e/README.md.
#
# Usage: INFISICAL_ORG_ID=<organization ID> test/e2e/aws-setup.sh [region]
#
# Run it once per AWS account, with credentials that can manage IAM and KMS.
# INFISICAL_ORG_ID is the ID of the Infisical organization of the tests;
# several IDs, separated by spaces, if more than one organization runs them.
# It creates:
#   - the IAM user infisical-provider-e2e with an access key. The tests give
#     the key to Infisical, for the AWS app connection, the dynamic secret and
#     the external KMS.
#   - the customer managed policy infisical-provider-e2e of that user. It
#     only allows what the tests need, on the resources the tests use. It
#     cannot attach or write policies, so the IAM users that the key can
#     create (under the path /infisical-e2e/) have no permissions. The
#     certificate syncs import, re-import and delete ACM certificates, which
#     have no names: the policy limits that to the certificates with the tag
#     InfisicalPkiSyncId, which Infisical sets
#     (backend/src/services/pki-sync/aws-certificate-manager in
#     Infisical/infisical). The key can add that tag to any certificate, so
#     use an AWS account for these tests only.
#   - a symmetric KMS key with the alias alias/infisical-provider-e2e, for the
#     external KMS. A KMS key costs a monthly fee.
#   - the IAM role infisical-provider-e2e-pam, for the PAM AWS IAM account.
#     Infisical Cloud assumes it, with the organization ID as the external ID
#     (https://infisical.com/docs/documentation/platform/pam/accounts/aws-iam).
#     It has no permissions.
#
# Resources that exist already are kept, and the policy is updated. An access
# key is only created when the user has none: the secret access key of an
# existing key cannot be read again.

set -euo pipefail

REGION="${1:-us-east-1}"
USER_NAME="infisical-provider-e2e"
KMS_ALIAS="alias/${USER_NAME}"
PAM_ROLE_NAME="${USER_NAME}-pam"
# The AWS accounts of Infisical Cloud, US and EU, that assume the PAM role.
INFISICAL_ACCOUNTS=(381492033652 345594589636)
read -r -a ORG_IDS <<<"${INFISICAL_ORG_ID:?set INFISICAL_ORG_ID to the ID of the Infisical organization of the tests}"
# The commas are the AWS CLI shorthand of one tag.
# shellcheck disable=SC2054
TAGS=(Key=purpose,Value=provider-infisical-e2e)

export AWS_REGION="${REGION}" AWS_PAGER=""
ACCOUNT_ID="$(aws sts get-caller-identity --query Account --output text)"
echo "AWS account ${ACCOUNT_ID}, region ${REGION}" >&2

create_user() {
  if aws iam get-user --user-name "$1" >/dev/null 2>&1; then
    echo "the IAM user $1 exists" >&2
  else
    aws iam create-user --user-name "$1" --tags "${TAGS[@]}" >/dev/null
    echo "created the IAM user $1" >&2
  fi
}

create_user "${USER_NAME}"

KMS_KEY_ID="$(aws kms describe-key --key-id "${KMS_ALIAS}" --query KeyMetadata.KeyId --output text 2>/dev/null || true)"
if [[ -z "${KMS_KEY_ID}" ]]; then
  KMS_KEY_ID="$(aws kms create-key --description "provider-infisical e2e external KMS" \
    --key-spec SYMMETRIC_DEFAULT --key-usage ENCRYPT_DECRYPT \
    --tags TagKey=purpose,TagValue=provider-infisical-e2e --query KeyMetadata.KeyId --output text)"
  aws kms create-alias --alias-name "${KMS_ALIAS}" --target-key-id "${KMS_KEY_ID}"
  echo "created the KMS key ${KMS_KEY_ID}" >&2
else
  echo "the KMS key ${KMS_KEY_ID} exists" >&2
fi

# The actions that list or describe cannot be limited to resources, and
# neither can importing a new certificate into ACM. The certificate sync to
# the load balancer only changes the listeners of the load balancers that
# run.sh creates, named infisical-e2e-<run ID>
# (https://infisical.com/docs/documentation/platform/pki/certificate-syncs/aws-elastic-load-balancer). The
# fixtures write SSM parameters under /infisical-e2e/ and Secrets Manager
# secrets whose names start with infisical-e2e. Under the IAM path
# /infisical-e2e/, run.sh creates the users of the secret rotations and the
# dynamic secret creates its users. The policy has no iam:AttachUserPolicy or
# iam:PutUserPolicy: with them, the key could create a user with
# administrator access.
POLICY="$(cat <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {"Sid": "ParameterStore", "Effect": "Allow",
     "Action": ["ssm:PutParameter", "ssm:GetParameters", "ssm:GetParametersByPath", "ssm:DeleteParameter", "ssm:DeleteParameters", "ssm:ListTagsForResource", "ssm:AddTagsToResource", "ssm:RemoveTagsFromResource"],
     "Resource": "arn:aws:ssm:${REGION}:${ACCOUNT_ID}:parameter/infisical-e2e/*"},
    {"Sid": "SecretsManager", "Effect": "Allow",
     "Action": ["secretsmanager:GetSecretValue", "secretsmanager:CreateSecret", "secretsmanager:UpdateSecret", "secretsmanager:PutSecretValue", "secretsmanager:DeleteSecret", "secretsmanager:DescribeSecret", "secretsmanager:TagResource", "secretsmanager:UntagResource"],
     "Resource": "arn:aws:secretsmanager:${REGION}:${ACCOUNT_ID}:secret:infisical-e2e*"},
    {"Sid": "KmsKey", "Effect": "Allow",
     "Action": ["kms:Encrypt", "kms:Decrypt", "kms:DescribeKey"],
     "Resource": "arn:aws:kms:${REGION}:${ACCOUNT_ID}:key/${KMS_KEY_ID}"},
    {"Sid": "TestUsers", "Effect": "Allow",
     "Action": ["iam:CreateUser", "iam:DeleteUser", "iam:GetUser", "iam:TagUser", "iam:CreateAccessKey", "iam:UpdateAccessKey", "iam:DeleteAccessKey", "iam:ListAccessKeys", "iam:DetachUserPolicy", "iam:DeleteUserPolicy", "iam:ListAttachedUserPolicies", "iam:ListUserPolicies", "iam:ListGroupsForUser"],
     "Resource": "arn:aws:iam::${ACCOUNT_ID}:user/infisical-e2e/*"},
    {"Sid": "PamRole", "Effect": "Allow", "Action": ["iam:GetRole"],
     "Resource": "arn:aws:iam::${ACCOUNT_ID}:role/${PAM_ROLE_NAME}"},
    {"Sid": "CertificateSyncAcm", "Effect": "Allow",
     "Action": ["acm:DescribeCertificate", "acm:ListTagsForCertificate"],
     "Resource": "arn:aws:acm:${REGION}:${ACCOUNT_ID}:certificate/*"},
    {"Sid": "CertificateSyncAcmImport", "Effect": "Allow", "Action": "acm:ImportCertificate", "Resource": "*",
     "Condition": {"Null": {"aws:RequestTag/InfisicalPkiSyncId": "false"}}},
    {"Sid": "CertificateSyncAcmOwn", "Effect": "Allow",
     "Action": ["acm:ImportCertificate", "acm:DeleteCertificate"],
     "Resource": "arn:aws:acm:${REGION}:${ACCOUNT_ID}:certificate/*",
     "Condition": {"Null": {"aws:ResourceTag/InfisicalPkiSyncId": "false"}}},
    {"Sid": "CertificateSyncAcmTags", "Effect": "Allow", "Action": "acm:AddTagsToCertificate",
     "Resource": "arn:aws:acm:${REGION}:${ACCOUNT_ID}:certificate/*",
     "Condition": {"ForAllValues:StringEquals": {"aws:TagKeys": ["InfisicalPkiSyncId", "InfisicalCertificate"]}}},
    {"Sid": "CertificateSyncListeners", "Effect": "Allow",
     "Action": ["elasticloadbalancing:AddListenerCertificates", "elasticloadbalancing:RemoveListenerCertificates", "elasticloadbalancing:ModifyListener"],
     "Resource": "arn:aws:elasticloadbalancing:${REGION}:${ACCOUNT_ID}:listener/app/infisical-e2e-*"},
    {"Sid": "Self", "Effect": "Allow", "Action": ["iam:GetUser"],
     "Resource": "arn:aws:iam::${ACCOUNT_ID}:user/${USER_NAME}"},
    {"Sid": "ListAndDescribe", "Effect": "Allow",
     "Action": ["ssm:DescribeParameters", "secretsmanager:ListSecrets", "secretsmanager:BatchGetSecretValue", "kms:ListAliases", "kms:ListKeys", "iam:ListUsers",
                "acm:ListCertificates",
                "elasticloadbalancing:DescribeLoadBalancers", "elasticloadbalancing:DescribeListeners", "elasticloadbalancing:DescribeListenerCertificates"],
     "Resource": "*"}
  ]
}
EOF
)"

POLICY_ARN="arn:aws:iam::${ACCOUNT_ID}:policy/${USER_NAME}"
if aws iam get-policy --policy-arn "${POLICY_ARN}" >/dev/null 2>&1; then
  # A policy keeps at most five versions: delete the oldest one that is not
  # the default before adding the new one.
  OLD_VERSIONS="$(aws iam list-policy-versions --policy-arn "${POLICY_ARN}" --query 'Versions[?!IsDefaultVersion].VersionId' --output text)"
  if [[ "$(wc -w <<<"${OLD_VERSIONS}")" -ge 4 ]]; then
    aws iam delete-policy-version --policy-arn "${POLICY_ARN}" --version-id "$(tr '\t' '\n' <<<"${OLD_VERSIONS}" | sort -V | head -1)"
  fi
  aws iam create-policy-version --policy-arn "${POLICY_ARN}" --policy-document "${POLICY}" --set-as-default >/dev/null
  echo "updated the policy ${POLICY_ARN}" >&2
else
  aws iam create-policy --policy-name "${USER_NAME}" --policy-document "${POLICY}" --tags "${TAGS[@]}" >/dev/null
  echo "created the policy ${POLICY_ARN}" >&2
fi
# A policy this size is too large for an inline policy of a user.
aws iam attach-user-policy --user-name "${USER_NAME}" --policy-arn "${POLICY_ARN}"

# The PAM role trusts the AWS accounts of Infisical Cloud, for the
# organizations of the tests only.
PRINCIPALS="$(printf '"arn:aws:iam::%s:root",' "${INFISICAL_ACCOUNTS[@]}")"
EXTERNAL_IDS="$(printf '"%s",' "${ORG_IDS[@]}")"
PAM_TRUST="{\"Version\": \"2012-10-17\", \"Statement\": [{\"Effect\": \"Allow\", \"Action\": \"sts:AssumeRole\",
  \"Principal\": {\"AWS\": [${PRINCIPALS%,}]},
  \"Condition\": {\"StringEquals\": {\"sts:ExternalId\": [${EXTERNAL_IDS%,}]}}}]}"
if aws iam get-role --role-name "${PAM_ROLE_NAME}" >/dev/null 2>&1; then
  aws iam update-assume-role-policy --role-name "${PAM_ROLE_NAME}" --policy-document "${PAM_TRUST}"
  echo "the IAM role ${PAM_ROLE_NAME} exists; updated its trust policy" >&2
else
  aws iam create-role --role-name "${PAM_ROLE_NAME}" --assume-role-policy-document "${PAM_TRUST}" \
    --description "Assumed by Infisical Cloud for the PAM AWS IAM account of the provider-infisical e2e tests" \
    --tags "${TAGS[@]}" >/dev/null
  echo "created the IAM role ${PAM_ROLE_NAME}" >&2
fi

EXISTING_KEYS="$(aws iam list-access-keys --user-name "${USER_NAME}" --query 'AccessKeyMetadata[].AccessKeyId' --output text)"
if [[ -n "${EXISTING_KEYS}" && "${EXISTING_KEYS}" != "None" ]]; then
  echo "${USER_NAME} has the access key ${EXISTING_KEYS}: keep using its settings, or delete it and run this script again for a new one. The other settings:" >&2
  cat <<EOF
INFISICAL_E2E_AWS_REGION=${REGION}
INFISICAL_E2E_AWS_KMS_KEY_ID=${KMS_KEY_ID}
EOF
  exit 0
fi

read -r ACCESS_KEY_ID SECRET_ACCESS_KEY < <(aws iam create-access-key --user-name "${USER_NAME}" \
  --query 'AccessKey.[AccessKeyId,SecretAccessKey]' --output text)
echo "created an access key of ${USER_NAME}; the settings for the e2e tests:" >&2

cat <<EOF
INFISICAL_E2E_AWS_ACCESS_KEY_ID=${ACCESS_KEY_ID}
INFISICAL_E2E_AWS_SECRET_ACCESS_KEY=${SECRET_ACCESS_KEY}
INFISICAL_E2E_AWS_REGION=${REGION}
INFISICAL_E2E_AWS_KMS_KEY_ID=${KMS_KEY_ID}
EOF
