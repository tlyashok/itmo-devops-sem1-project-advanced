#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

# CI supplies its own PostgreSQL service. Remote deployment is always explicit.
if [[ ${1:-} == --deploy ]]; then
  : "${VM_IP:?Specify VM_IP}" "${SSH_KEY:?Specify SSH_KEY}" "${VM_USER:?Specify VM_USER}"
  [[ "$VM_IP" =~ ^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$ && "$VM_USER" =~ ^[a-z_][a-z0-9_-]*$ && -f "$SSH_KEY" ]] || {
    echo 'Check VM_IP, VM_USER and SSH_KEY' >&2; exit 2;
  }
  target="$VM_USER@$VM_IP"
  opts=(-i "$SSH_KEY" -o BatchMode=yes -o ConnectTimeout=10 -o StrictHostKeyChecking=yes)
  arch=$(ssh "${opts[@]}" "$target" uname -m)
  case "$arch" in
    x86_64) arch=amd64 ;;
    aarch64) arch=arm64 ;;
    *) echo "Unsupported VM CPU: $arch" >&2; exit 2 ;;
  esac
  mkdir -p bin
  GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o bin/prices-linux .
  tmp=$(ssh "${opts[@]}" "$target" 'mktemp -d /tmp/prices.XXXXXXXX')
  [[ "$tmp" =~ ^/tmp/prices\.[[:alnum:]]+$ ]] || exit 1
  scp "${opts[@]}" bin/prices-linux scripts/install-vm.sh "$target:$tmp/" >&2
  ssh "${opts[@]}" "$target" "cd '$tmp' && sudo -n bash install-vm.sh && rm -f prices-linux install-vm.sh && cd / && rmdir '$tmp'" >&2
  printf '%s\n' "$VM_IP"
  exit 0
fi
if [[ $# != 0 ]]; then echo "Usage: $0 [--deploy]" >&2; exit 2; fi
if [[ ! -f bin/prices ]]; then bash scripts/prepare.sh; fi
if [[ ${GITHUB_ACTIONS:-false} == true ]]; then
  nohup ./bin/prices >bin/prices.log 2>&1 </dev/null &
  pid=$!
  for _ in {1..30}; do
    kill -0 "$pid" 2>/dev/null || break
    if curl -fsS http://localhost:8080/api/v0/prices -o /dev/null; then exit 0; fi
    sleep 1
  done
  cat bin/prices.log >&2
  exit 1
fi
exec ./bin/prices
