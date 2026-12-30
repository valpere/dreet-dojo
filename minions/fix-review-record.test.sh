#!/usr/bin/env bash
# Test of fix-review-record.sh; touches neither GitHub nor the real telemetry.
set -euo pipefail
dir=$(mktemp -d); trap 'rm -rf "$dir"' EXIT
for n in 1 2 3; do
  printf 'model-%s\n%s00' "$n" "$n" >"$dir/round_$n.meta"
  echo '[]' >"$dir/round_$n.findings.json"
done
echo '[{},{}]' >"$dir/round_2.findings.json"
echo prose >"$dir/round_3.unparsed.txt"
TELEMETRY="$dir/t.jsonl" "$(dirname "$0")/fix-review-record.sh" 7 "$dir" 1 0 1 2
got=$(jq -sc 'map([.pr_number,.round_number,.model,.findings_count,.parse_ok,.duration_ms,.confirmed,.added_new,.wall_time_ms])' "$dir/t.jsonl")
want='[[7,1,"model-1",0,true,100,null,null,null],[7,2,"model-2",2,true,200,null,null,null],[7,3,"model-3",0,false,300,null,null,null],[7,"arbiter","claude",null,null,null,1,2,600]]'
[[ $got == "$want" ]] || { echo "FAIL: $got"; exit 1; }
! TELEMETRY="$dir/t.jsonl" "$(dirname "$0")/fix-review-record.sh" 7 "$dir/missing" 0 0 0 0 2>/dev/null || { echo "FAIL: missing run dir accepted"; exit 1; }
[[ $(wc -l <"$dir/t.jsonl") == 4 ]] || { echo "FAIL: rows written for a bad run"; exit 1; }
echo ok
for bad in 'x 0 0 0 0' '7 one 0 0 0'; do
  read -r pr c e d a <<<"$bad"
  ! out=$(TELEMETRY="$dir/t.jsonl" "$(dirname "$0")/fix-review-record.sh" "$pr" "$dir" "$c" "$e" "$d" "$a" 2>&1) && [[ $out == *"not a number"* ]] || { echo "FAIL: $bad: $out"; exit 1; }
done
echo ok-args
