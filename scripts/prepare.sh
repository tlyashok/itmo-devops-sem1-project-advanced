#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
for tool in go psql; do
  command -v "$tool" >/dev/null || { echo "Missing dependency: $tool" >&2; exit 1; }
done
go mod download
mkdir -p bin
go build -o bin/prices .
export PGPASSWORD="${POSTGRES_PASSWORD:-val1dat0r}"
psql -X -v ON_ERROR_STOP=1 -h "${POSTGRES_HOST:-localhost}" -p "${POSTGRES_PORT:-5432}" \
  -U "${POSTGRES_USER:-validator}" -d "${POSTGRES_DB:-project-sem-1}" -f schema.sql
