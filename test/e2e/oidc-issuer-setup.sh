#!/usr/bin/env bash
# Creates the S3 bucket that serves the OIDC discovery documents of the kind
# clusters of the e2e tests, for TestSelfHostedOIDC. See test/e2e/README.md.
#
# Usage: test/e2e/oidc-issuer-setup.sh [region]
#
# Run it once per AWS account, after test/e2e/aws-setup.sh, with credentials
# that can manage S3 and IAM. It creates:
#   - the bucket infisical-e2e-oidc-<hash of the account ID>. Anyone can read
#     its objects: Infisical fetches the discovery document and the public
#     keys of each cluster from it. A lifecycle rule deletes objects after a
#     day.
#   - the customer managed policy infisical-provider-e2e-oidc-issuer of the
#     IAM user infisical-provider-e2e, which lets run.sh write and delete the
#     objects of the bucket.
#
# The objects are public keys and discovery documents, nothing secret. Use a
# dedicated AWS account for the e2e tests anyway, as for aws-setup.sh.
#
# Resources that exist already are kept, and their settings are updated.

set -euo pipefail

REGION="${1:-${INFISICAL_E2E_AWS_REGION:-us-east-1}}"
USER_NAME="infisical-provider-e2e"
POLICY_NAME="${USER_NAME}-oidc-issuer"

export AWS_REGION="${REGION}" AWS_PAGER=""
ACCOUNT_ID="$(aws sts get-caller-identity --query Account --output text)"
# run.sh derives the same name. The hash keeps the account ID out of the
# issuer URL, which the logs of the e2e tests show.
BUCKET="infisical-e2e-oidc-$(printf '%s' "${ACCOUNT_ID}" | shasum -a 256 | cut -c1-16)"
echo "AWS account ${ACCOUNT_ID}, region ${REGION}, bucket ${BUCKET}" >&2

if ! aws iam get-user --user-name "${USER_NAME}" >/dev/null 2>&1; then
  echo "the IAM user ${USER_NAME} does not exist: run test/e2e/aws-setup.sh first" >&2
  exit 1
fi

if aws s3api head-bucket --bucket "${BUCKET}" >/dev/null 2>&1; then
  echo "the bucket ${BUCKET} exists" >&2
else
  if [[ "${REGION}" == "us-east-1" ]]; then
    aws s3api create-bucket --bucket "${BUCKET}" >/dev/null
  else
    aws s3api create-bucket --bucket "${BUCKET}" --create-bucket-configuration "LocationConstraint=${REGION}" >/dev/null
  fi
  echo "created the bucket ${BUCKET}" >&2
fi
aws s3api put-bucket-tagging --bucket "${BUCKET}" --tagging 'TagSet=[{Key=purpose,Value=provider-infisical-e2e}]'

# The bucket policy makes the objects public; ACLs stay blocked.
aws s3api put-public-access-block --bucket "${BUCKET}" --public-access-block-configuration \
  BlockPublicAcls=true,IgnorePublicAcls=true,BlockPublicPolicy=false,RestrictPublicBuckets=false
aws s3api put-bucket-policy --bucket "${BUCKET}" --policy "$(cat <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {"Sid": "PublicRead", "Effect": "Allow", "Principal": "*", "Action": "s3:GetObject", "Resource": "arn:aws:s3:::${BUCKET}/*"},
    {"Sid": "TLSOnly", "Effect": "Deny", "Principal": "*", "Action": "s3:*",
     "Resource": ["arn:aws:s3:::${BUCKET}", "arn:aws:s3:::${BUCKET}/*"],
     "Condition": {"Bool": {"aws:SecureTransport": "false"}}}
  ]
}
EOF
)"
aws s3api put-bucket-lifecycle-configuration --bucket "${BUCKET}" --lifecycle-configuration \
  '{"Rules":[{"ID":"expire-runs","Status":"Enabled","Filter":{"Prefix":"runs/"},"Expiration":{"Days":1}}]}' >/dev/null

POLICY="$(cat <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {"Sid": "OidcIssuerBucket", "Effect": "Allow", "Action": "s3:ListBucket", "Resource": "arn:aws:s3:::${BUCKET}"},
    {"Sid": "OidcIssuerObjects", "Effect": "Allow", "Action": ["s3:PutObject", "s3:DeleteObject"], "Resource": "arn:aws:s3:::${BUCKET}/runs/*"}
  ]
}
EOF
)"
POLICY_ARN="arn:aws:iam::${ACCOUNT_ID}:policy/${POLICY_NAME}"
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
  aws iam create-policy --policy-name "${POLICY_NAME}" --policy-document "${POLICY}" --tags Key=purpose,Value=provider-infisical-e2e >/dev/null
  echo "created the policy ${POLICY_ARN}" >&2
fi
aws iam attach-user-policy --user-name "${USER_NAME}" --policy-arn "${POLICY_ARN}"
echo "the e2e tests find the bucket by its name; no new settings are needed" >&2
