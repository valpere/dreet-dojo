#!/usr/bin/env bash
# The prompt substitution of fix-review-rounds.sh must keep "&" of the diff literal.
set -euo pipefail
assemble=$(grep -F "echo 'DIFF=" "$(dirname "$0")/fix-review-rounds.sh")
code=$(eval "$assemble")
got=$(bash -c 'gh() { echo "a && b >&2 | c"; }; PR_NUMBER=1 PROJECT_CONTEXT="x & y" PROMPT_TEMPLATE="{PROJECT_CONTEXT}/{DIFF}"; eval "$1"; printf %s "$PROMPT"' _ "$code")
[[ $got == 'x & y/a && b >&2 | c' ]] || { echo "FAIL: $got"; exit 1; }
echo ok
