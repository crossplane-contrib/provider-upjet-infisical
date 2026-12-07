#!/bin/bash
# The user data of the EC2 instance that runs the database servers of the e2e
# tests (Amazon Linux 2023). run.sh replaces __PASSWORD__ with the random
# password of the run before it starts the instance. Every server takes the
# same password, which also meets the password rules of SQL Server.
#
# Infisical Cloud reaches the servers through their public ports, which the
# security group opens to Infisical's IP addresses only. The rotation users
# exist twice, once per scope of TestLifecycle (clus, name), so that the
# cluster scoped and the namespaced rotations never rotate the same user.
# Port 8080 answers "ready" once every server accepts connections.
#
# No set -x: it would write the password to the console output of the
# instance and to /var/log/cloud-init-output.log.
set -euo pipefail

PASSWORD='__PASSWORD__'
# The instance terminates itself after two hours, also when run.sh cannot.
shutdown -h +120

dnf install -y docker
systemctl enable --now docker
docker network create e2e

retry() {
  local attempt
  for attempt in $(seq 1 90); do
    if "$@"; then return 0; fi
    sleep 5
  done
  return 1
}

# PostgreSQL: the app connection, the credential rotation, and the database
# of LiteLLM.
mkdir -p /e2e/postgres
cat >/e2e/postgres/init.sql <<EOF
CREATE USER e2e_rotation_clus_1 PASSWORD '${PASSWORD}';
CREATE USER e2e_rotation_clus_2 PASSWORD '${PASSWORD}';
CREATE USER e2e_rotation_name_1 PASSWORD '${PASSWORD}';
CREATE USER e2e_rotation_name_2 PASSWORD '${PASSWORD}';
CREATE DATABASE litellm;
EOF
docker run -d --name postgres --network e2e -p 5432:5432 \
  -e POSTGRES_USER=e2e_admin -e POSTGRES_PASSWORD="${PASSWORD}" -e POSTGRES_DB=e2e \
  -v /e2e/postgres:/docker-entrypoint-initdb.d:ro postgres:16.16-alpine

# MySQL: the app connection and the credential rotation.
mkdir -p /e2e/mysql
cat >/e2e/mysql/init.sql <<EOF
CREATE USER 'e2e_rotation_clus_1'@'%' IDENTIFIED BY '${PASSWORD}';
CREATE USER 'e2e_rotation_clus_2'@'%' IDENTIFIED BY '${PASSWORD}';
CREATE USER 'e2e_rotation_name_1'@'%' IDENTIFIED BY '${PASSWORD}';
CREATE USER 'e2e_rotation_name_2'@'%' IDENTIFIED BY '${PASSWORD}';
-- Infisical logs in as the rotated user, to the database of the connection.
GRANT SELECT ON e2e.* TO 'e2e_rotation_clus_1'@'%', 'e2e_rotation_clus_2'@'%', 'e2e_rotation_name_1'@'%', 'e2e_rotation_name_2'@'%';
EOF
docker run -d --name mysql --network e2e -p 3306:3306 \
  -e MYSQL_ROOT_PASSWORD="${PASSWORD}" -e MYSQL_DATABASE=e2e \
  -v /e2e/mysql:/docker-entrypoint-initdb.d:ro mysql:8.4.11

# Microsoft SQL Server: the app connection and the credential rotation. It has
# no init scripts, so the logins are created once it runs.
docker run -d --name mssql --network e2e -p 1433:1433 \
  -e ACCEPT_EULA=Y -e MSSQL_SA_PASSWORD="${PASSWORD}" \
  mcr.microsoft.com/mssql/server:2022-CU27-ubuntu-22.04

# Oracle Database Free: the app connection and the credential rotation, in
# the pluggable database FREEPDB1.
mkdir -p /e2e/oracle
cat >/e2e/oracle/init.sql <<EOF
ALTER SESSION SET CONTAINER=FREEPDB1;
-- Unquoted, so Oracle stores the names in upper case. Infisical quotes the
-- user name in ALTER USER but not when it logs in, so the fixture uses the
-- upper case names, which work in both.
CREATE USER e2e_rotation_clus_1 IDENTIFIED BY "${PASSWORD}";
CREATE USER e2e_rotation_clus_2 IDENTIFIED BY "${PASSWORD}";
CREATE USER e2e_rotation_name_1 IDENTIFIED BY "${PASSWORD}";
CREATE USER e2e_rotation_name_2 IDENTIFIED BY "${PASSWORD}";
GRANT CREATE SESSION TO e2e_rotation_clus_1, e2e_rotation_clus_2, e2e_rotation_name_1, e2e_rotation_name_2;
EOF
docker run -d --name oracle --network e2e -p 1521:1521 \
  -e ORACLE_PASSWORD="${PASSWORD}" \
  -v /e2e/oracle:/container-entrypoint-initdb.d:ro gvenzl/oracle-free:23.26.2-slim

# Samba as an Active Directory domain controller: the LDAP app connection and
# the password rotation of one user per scope. Infisical only rotates
# Active Directory passwords, through unicodePwd over LDAPS
# (backend/src/ee/services/secret-rotation-v2/ldap-password in
# Infisical/infisical). The domain is e2e.test (DC=e2e,DC=test), and Samba
# serves LDAPS on port 636 with a self-signed certificate. The password
# settings allow a rotation right after the last one.
cat >/e2e/samba.sh <<'EOF'
set -e
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq samba samba-ad-dc ldap-utils >/dev/null
rm -f /etc/samba/smb.conf
samba-tool domain provision --realm=E2E.TEST --domain=E2E --server-role=dc \
  --dns-backend=SAMBA_INTERNAL --adminpass="${PASSWORD}"
samba-tool domain passwordsettings set --complexity=off --history-length=0 --min-pwd-age=0 --max-pwd-age=0
for scope in clus name; do
  samba-tool user create "e2e-rotation-${scope}" "${PASSWORD}"
done
touch /provisioned
exec samba -F
EOF
docker run -d --name samba --network e2e --hostname dc1 --privileged -p 636:636 \
  -e PASSWORD="${PASSWORD}" -v /e2e/samba.sh:/samba.sh:ro ubuntu:24.04 bash /samba.sh

# MongoDB: the dynamic secret, which creates users in the database admin.
docker run -d --name mongodb --network e2e -p 27017:27017 \
  -e MONGO_INITDB_ROOT_USERNAME=e2e_admin -e MONGO_INITDB_ROOT_PASSWORD="${PASSWORD}" \
  mongo:7.0.45

# LiteLLM: the app connection and the API key rotation. Virtual keys need its
# database. The master key must start with sk-. The check goes over TCP:
# during the first start, PostgreSQL runs the init scripts on the Unix socket
# only and then restarts. LiteLLM restarts if it still cannot reach it.
retry docker exec -e PGPASSWORD="${PASSWORD}" postgres psql -h 127.0.0.1 -U e2e_admin -d litellm -c 'SELECT 1'
docker run -d --name litellm --network e2e -p 4000:4000 --restart on-failure \
  -e LITELLM_MASTER_KEY="sk-${PASSWORD}" \
  -e DATABASE_URL="postgresql://e2e_admin:${PASSWORD}@postgres:5432/litellm" \
  ghcr.io/berriai/litellm:v1.83.10-stable

# Wait for every server, and create what has no init scripts.
retry docker exec mysql mysqladmin ping -h 127.0.0.1 -uroot -p"${PASSWORD}" --silent
retry docker exec mssql /opt/mssql-tools18/bin/sqlcmd -C -S localhost -U sa -P "${PASSWORD}" -Q "SELECT 1"
for login in e2e_rotation_clus_1 e2e_rotation_clus_2 e2e_rotation_name_1 e2e_rotation_name_2; do
  docker exec mssql /opt/mssql-tools18/bin/sqlcmd -C -S localhost -U sa -P "${PASSWORD}" \
    -Q "CREATE LOGIN ${login} WITH PASSWORD = '${PASSWORD}'"
done
retry docker exec oracle healthcheck.sh
retry docker exec samba test -f /provisioned
retry docker exec -e LDAPTLS_REQCERT=never samba ldapwhoami -x -H ldaps://localhost:636 \
  -D CN=Administrator,CN=Users,DC=e2e,DC=test -w "${PASSWORD}"
retry docker exec mongodb mongosh --quiet -u e2e_admin -p "${PASSWORD}" --eval 'db.runCommand({ping: 1})'
retry curl -sf http://localhost:4000/health/liveliness

mkdir -p /e2e/ready
echo ready >/e2e/ready/index.html
nohup python3 -m http.server 8080 --directory /e2e/ready >/dev/null 2>&1 &
