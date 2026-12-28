#!/usr/bin/env bash
# For a dedicated, clean Ubuntu/Debian training VM only.
set -euo pipefail
[[ $EUID -eq 0 && -f prices-linux ]] || exit 2
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y postgresql postgresql-client curl
systemctl enable --now postgresql
as_pg() { (cd / && runuser -u postgres -- "$@"); }
as_pg psql -X -v ON_ERROR_STOP=1 <<'SQL'
SELECT 'CREATE ROLE validator LOGIN PASSWORD ''val1dat0r'''
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname='validator') \gexec
SELECT 'CREATE DATABASE "project-sem-1" OWNER validator'
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname='project-sem-1') \gexec
SQL
PGPASSWORD=val1dat0r psql -X -h localhost -U validator -d project-sem-1 -c 'SELECT 1'
install -m 0755 prices-linux /usr/local/bin/semester-prices
cat >/etc/systemd/system/semester-prices.service <<'UNIT'
[Unit]
Description=Semester prices API
After=network.target postgresql.service
Requires=postgresql.service

[Service]
DynamicUser=yes
ExecStart=/usr/local/bin/semester-prices
Restart=on-failure
PrivateTmp=yes
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
Environment=HTTP_ADDR=127.0.0.1:8080

[Install]
WantedBy=multi-user.target
UNIT
systemctl daemon-reload
systemctl enable semester-prices
systemctl restart semester-prices
curl --retry 8 --retry-connrefused --retry-delay 1 -fsS http://127.0.0.1:8080/api/v0/prices -o /dev/null
