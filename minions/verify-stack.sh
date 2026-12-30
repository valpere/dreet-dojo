#!/usr/bin/env bash
# usage: verify-stack.sh [cdp-scenario.mjs]   (default: minions/ui-smoke.mjs)
# Builds the working tree into a throwaway compose project on port 18787, runs
# "dreet validate" and the UI scenario, then removes the project and its volumes.
# The real stack on 8787, its image and its history are not touched.
set -euo pipefail
cd "$(dirname "$0")/.."
scenario=${1:-minions/ui-smoke.mjs}
override=$(mktemp --suffix=.yml)
cat >"$override" <<'YML'
services:
  dreet:
    image: dreet-dojo:verify
    ports: !override
      - "127.0.0.1:18787:8787"
YML
compose() { docker compose -p dreet-verify -f docker-compose.yml -f "$override" "$@"; }
trap 'compose down -v >/dev/null 2>&1; rm -f "$override"' EXIT

compose up -d --build --quiet-pull >/dev/null
curl -fsS --retry 30 --retry-delay 1 --retry-all-errors http://127.0.0.1:18787/api/health
echo
compose exec -T dreet dreet validate --decks /app/decks
timeout 180 minions/cdp-run.mjs http://127.0.0.1:18787 "$scenario"
