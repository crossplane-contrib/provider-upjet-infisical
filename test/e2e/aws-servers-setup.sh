#!/usr/bin/env bash
# Creates the AWS resources that start the database servers of the e2e tests
# on EC2, and prints the setting for them. See test/e2e/README.md.
#
# Usage: test/e2e/aws-servers-setup.sh [region]
#
# The region defaults to INFISICAL_E2E_AWS_REGION, the region in which run.sh
# starts the instance, and then to us-east-1.
#
# Run it once per AWS account, with credentials that can manage IAM and EC2.
# The account needs the OpenID Connect provider of GitHub Actions
# (token.actions.githubusercontent.com). It creates:
#   - the IAM role infisical-provider-e2e-servers, without access keys. The
#     E2E workflow of this repository assumes it with the OpenID Connect token
#     of GitHub Actions, and run.sh assumes it from the credentials of the
#     account for a local run. It can only start, list and terminate the
#     instances that are tagged for the e2e servers (of one instance type),
#     and create and delete the load balancers named infisical-e2e-* and the
#     ACM certificates that are tagged for the e2e servers. run.sh creates
#     an internal load balancer per run, for the certificate sync to a load
#     balancer. The first load balancer of an account creates the
#     service-linked role of Elastic Load Balancing, which the role may
#     create too. The role can add the tag to any certificate, so use an AWS
#     account for these tests only.
#   - the security group infisical-provider-e2e-servers in the default VPC.
#     Only the outbound IP addresses of Infisical Cloud reach the database
#     ports (https://infisical.com/docs/documentation/setup/networking).
#     Port 8080 is open to everyone: it only answers "ready" once the servers
#     run, so that run.sh can wait for them.
#
# Resources that exist already are kept, and the policies and rules are
# updated.

set -euo pipefail

REGION="${1:-${INFISICAL_E2E_AWS_REGION:-us-east-1}}"
NAME="infisical-provider-e2e-servers"
REPOSITORY="crossplane-contrib/provider-upjet-infisical"
# The repository uses immutable OIDC subject claims, which name the owner and
# the repository with their IDs: repo:<owner>@<owner ID>/<repo>@<repo ID>:...
# (gh api repos/crossplane-contrib/provider-upjet-infisical/actions/oidc/customization/sub).
# The trust policy accepts both forms.
REPOSITORY_IMMUTABLE="crossplane-contrib@65389701/provider-upjet-infisical@1472227127"
PURPOSE="provider-infisical-e2e-servers"
# The only instance type the role can start: SERVERS_INSTANCE_TYPE in run.sh.
INSTANCE_TYPE="t3.large"
# The outbound IP addresses of Infisical Cloud, US and EU.
INFISICAL_IPS=(3.215.209.139 100.55.172.40 3.72.169.163 51.102.78.137)
# PostgreSQL, MySQL, Microsoft SQL Server, Oracle, LDAPS, LiteLLM, MongoDB.
DATABASE_PORTS=(5432 3306 1433 1521 636 4000 27017)
READY_PORT=8080

export AWS_REGION="${REGION}" AWS_PAGER=""
ACCOUNT_ID="$(aws sts get-caller-identity --query Account --output text)"
echo "AWS account ${ACCOUNT_ID}, region ${REGION}" >&2
OIDC_PROVIDER="arn:aws:iam::${ACCOUNT_ID}:oidc-provider/token.actions.githubusercontent.com"
aws iam get-open-id-connect-provider --open-id-connect-provider-arn "${OIDC_PROVIDER}" >/dev/null

VPC_ID="$(aws ec2 describe-vpcs --filters Name=isDefault,Values=true --query 'Vpcs[0].VpcId' --output text)"
GROUP_ID="$(aws ec2 describe-security-groups --filters Name=vpc-id,Values="${VPC_ID}" Name=group-name,Values="${NAME}" \
  --query 'SecurityGroups[0].GroupId' --output text)"
if [[ "${GROUP_ID}" == "None" ]]; then
  GROUP_ID="$(aws ec2 create-security-group --group-name "${NAME}" --vpc-id "${VPC_ID}" \
    --description "provider-infisical e2e servers, reachable by Infisical Cloud" \
    --tag-specifications "ResourceType=security-group,Tags=[{Key=purpose,Value=${PURPOSE}}]" \
    --query GroupId --output text)"
  echo "created the security group ${GROUP_ID}" >&2
else
  echo "the security group ${GROUP_ID} exists" >&2
fi

# Replace the ingress rules with the ones above.
OLD_RULES="$(aws ec2 describe-security-group-rules --filters Name=group-id,Values="${GROUP_ID}" \
  --query 'SecurityGroupRules[?!IsEgress].SecurityGroupRuleId' --output text)"
if [[ -n "${OLD_RULES}" ]]; then
  # shellcheck disable=SC2086
  aws ec2 revoke-security-group-ingress --group-id "${GROUP_ID}" --security-group-rule-ids ${OLD_RULES} >/dev/null
fi
PERMISSIONS="["
for port in "${DATABASE_PORTS[@]}"; do
  ranges=""
  for ip in "${INFISICAL_IPS[@]}"; do
    ranges+="{\"CidrIp\":\"${ip}/32\",\"Description\":\"Infisical Cloud\"},"
  done
  PERMISSIONS+="{\"IpProtocol\":\"tcp\",\"FromPort\":${port},\"ToPort\":${port},\"IpRanges\":[${ranges%,}]},"
done
PERMISSIONS+="{\"IpProtocol\":\"tcp\",\"FromPort\":${READY_PORT},\"ToPort\":${READY_PORT},\"IpRanges\":[{\"CidrIp\":\"0.0.0.0/0\",\"Description\":\"readiness only\"}]}]"
aws ec2 authorize-security-group-ingress --group-id "${GROUP_ID}" --ip-permissions "${PERMISSIONS}" >/dev/null
echo "set the ingress rules of ${GROUP_ID}" >&2

TRUST="$(cat <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {"Sid": "GitHubActions", "Effect": "Allow",
     "Principal": {"Federated": "${OIDC_PROVIDER}"},
     "Action": "sts:AssumeRoleWithWebIdentity",
     "Condition": {
       "StringEquals": {"token.actions.githubusercontent.com:aud": "sts.amazonaws.com"},
       "StringLike": {"token.actions.githubusercontent.com:sub": ["repo:${REPOSITORY}:*", "repo:${REPOSITORY_IMMUTABLE}:*"]}}},
    {"Sid": "LocalRuns", "Effect": "Allow",
     "Principal": {"AWS": "arn:aws:iam::${ACCOUNT_ID}:root"},
     "Action": "sts:AssumeRole"}
  ]
}
EOF
)"

# RunInstances also needs the subnet, security group, image and network
# interface, which carry no tags of the request.
POLICY="$(cat <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {"Sid": "RunTaggedInstances", "Effect": "Allow", "Action": "ec2:RunInstances",
     "Resource": "arn:aws:ec2:${REGION}:${ACCOUNT_ID}:instance/*",
     "Condition": {"StringEquals": {"aws:RequestTag/purpose": "${PURPOSE}", "ec2:InstanceType": "${INSTANCE_TYPE}"}}},
    {"Sid": "RunTaggedVolumes", "Effect": "Allow", "Action": "ec2:RunInstances",
     "Resource": "arn:aws:ec2:${REGION}:${ACCOUNT_ID}:volume/*",
     "Condition": {"StringEquals": {"aws:RequestTag/purpose": "${PURPOSE}"}}},
    {"Sid": "RunInstancesWith", "Effect": "Allow", "Action": "ec2:RunInstances",
     "Resource": ["arn:aws:ec2:${REGION}:${ACCOUNT_ID}:subnet/*",
                  "arn:aws:ec2:${REGION}:${ACCOUNT_ID}:network-interface/*",
                  "arn:aws:ec2:${REGION}:${ACCOUNT_ID}:security-group/${GROUP_ID}",
                  "arn:aws:ec2:${REGION}::image/*"]},
    {"Sid": "TagOnRun", "Effect": "Allow", "Action": "ec2:CreateTags",
     "Resource": ["arn:aws:ec2:${REGION}:${ACCOUNT_ID}:instance/*", "arn:aws:ec2:${REGION}:${ACCOUNT_ID}:volume/*"],
     "Condition": {"StringEquals": {"ec2:CreateAction": "RunInstances"}}},
    {"Sid": "TerminateTaggedInstances", "Effect": "Allow", "Action": "ec2:TerminateInstances",
     "Resource": "arn:aws:ec2:${REGION}:${ACCOUNT_ID}:instance/*",
     "Condition": {"StringEquals": {"aws:ResourceTag/purpose": "${PURPOSE}"}}},
    {"Sid": "Describe", "Effect": "Allow",
     "Action": ["ec2:DescribeInstances", "ec2:DescribeSubnets", "ec2:DescribeSecurityGroups", "ec2:DescribeImages"],
     "Resource": "*"},
    {"Sid": "LoadBalancerServiceRole", "Effect": "Allow", "Action": "iam:CreateServiceLinkedRole",
     "Resource": "arn:aws:iam::${ACCOUNT_ID}:role/aws-service-role/elasticloadbalancing.amazonaws.com/AWSServiceRoleForElasticLoadBalancing",
     "Condition": {"StringEquals": {"iam:AWSServiceName": "elasticloadbalancing.amazonaws.com"}}},
    {"Sid": "CreateTaggedLoadBalancers", "Effect": "Allow", "Action": "elasticloadbalancing:CreateLoadBalancer",
     "Resource": "arn:aws:elasticloadbalancing:${REGION}:${ACCOUNT_ID}:loadbalancer/app/infisical-e2e-*",
     "Condition": {"StringEquals": {"aws:RequestTag/purpose": "${PURPOSE}"}}},
    {"Sid": "TagOnCreate", "Effect": "Allow", "Action": "elasticloadbalancing:AddTags",
     "Resource": ["arn:aws:elasticloadbalancing:${REGION}:${ACCOUNT_ID}:loadbalancer/app/infisical-e2e-*",
                  "arn:aws:elasticloadbalancing:${REGION}:${ACCOUNT_ID}:listener/app/infisical-e2e-*"],
     "Condition": {"StringEquals": {"elasticloadbalancing:CreateAction": ["CreateLoadBalancer", "CreateListener"]}}},
    {"Sid": "ManageLoadBalancers", "Effect": "Allow",
     "Action": ["elasticloadbalancing:CreateListener", "elasticloadbalancing:DeleteLoadBalancer"],
     "Resource": ["arn:aws:elasticloadbalancing:${REGION}:${ACCOUNT_ID}:loadbalancer/app/infisical-e2e-*",
                  "arn:aws:elasticloadbalancing:${REGION}:${ACCOUNT_ID}:listener/app/infisical-e2e-*"]},
    {"Sid": "ImportTaggedCertificates", "Effect": "Allow",
     "Action": ["acm:ImportCertificate", "acm:AddTagsToCertificate"],
     "Resource": "*",
     "Condition": {"StringEquals": {"aws:RequestTag/purpose": "${PURPOSE}"}}},
    {"Sid": "DeleteTaggedCertificates", "Effect": "Allow",
     "Action": ["acm:DeleteCertificate", "acm:DescribeCertificate"],
     "Resource": "arn:aws:acm:${REGION}:${ACCOUNT_ID}:certificate/*",
     "Condition": {"StringEquals": {"aws:ResourceTag/purpose": "${PURPOSE}"}}},
    {"Sid": "DescribeLoadBalancers", "Effect": "Allow",
     "Action": ["elasticloadbalancing:DescribeLoadBalancers", "elasticloadbalancing:DescribeListeners", "acm:ListCertificates", "acm:ListTagsForCertificate"],
     "Resource": "*"},
    {"Sid": "LatestImage", "Effect": "Allow", "Action": "ssm:GetParameters",
     "Resource": "arn:aws:ssm:${REGION}::parameter/aws/service/ami-amazon-linux-latest/*"}
  ]
}
EOF
)"

if aws iam get-role --role-name "${NAME}" >/dev/null 2>&1; then
  aws iam update-assume-role-policy --role-name "${NAME}" --policy-document "${TRUST}"
  echo "the IAM role ${NAME} exists; updated its trust policy" >&2
else
  aws iam create-role --role-name "${NAME}" --assume-role-policy-document "${TRUST}" \
    --max-session-duration 7200 --description "Starts the EC2 servers and load balancer of the provider-infisical e2e tests" \
    --tags "Key=purpose,Value=${PURPOSE}" >/dev/null
  echo "created the IAM role ${NAME}" >&2
fi
aws iam put-role-policy --role-name "${NAME}" --policy-name "${NAME}" --policy-document "${POLICY}"
echo "set the policy of ${NAME}" >&2

cat <<EOF
INFISICAL_E2E_SERVERS_ROLE_ARN=arn:aws:iam::${ACCOUNT_ID}:role/${NAME}
INFISICAL_E2E_SERVERS_SECURITY_GROUP_ID=${GROUP_ID}
EOF
