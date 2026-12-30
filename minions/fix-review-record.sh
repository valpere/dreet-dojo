#!/usr/bin/env bash
# usage: fix-review-record.sh <PR> <RUN_DIR> <confirmed> <escalated> <dismissed> <added> [comment.md]
# Appends the /fix-review telemetry of a fix-review-rounds.sh run and posts the PR comment.
set -euo pipefail
[[ $# -ge 6 ]] || { sed -n '2,3p' "$0" >&2; exit 2; }
pr=$1 run=$2 confirmed=$3 escalated=$4 dismissed=$5 added=$6 comment=${7:-}
for v in "$pr" "$confirmed" "$escalated" "$dismissed" "$added"; do
  [[ $v =~ ^[0-9]+$ ]] || { echo "fix-review-record: not a number: $v" >&2; exit 2; }
done
file=${TELEMETRY:-$(dirname "$0")/../.claude/skills/fix-review/telemetry.jsonl}
ts=$(date -u +%FT%TZ)
rows='' wall=0
for n in 1 2 3; do
  [[ -f $run/round_$n.meta ]] || { echo "fix-review-record: no $run/round_$n.meta" >&2; exit 1; }
  ok=true; [[ -f $run/round_$n.unparsed.txt ]] && ok=false
  ms=$(sed -n 2p "$run/round_$n.meta")
  wall=$((wall + ms)) # the rounds run one after another
  rows+=$(jq -cn --arg ts "$ts" --argjson pr "$pr" --argjson n "$n" --arg m "$(sed -n 1p "$run/round_$n.meta")" \
    --argjson f "$(jq length "$run/round_$n.findings.json")" --argjson ok "$ok" --argjson ms "$ms" \
    '{timestamp:$ts,pr_number:$pr,round_number:$n,model:$m,provider:"ollama",findings_count:$f,parse_ok:$ok,
      prompt_tokens:null,completion_tokens:null,estimated_cost_usd:null,duration_ms:$ms}')$'\n'
done
rows+=$(jq -cn --arg ts "$ts" --argjson pr "$pr" --argjson c "$confirmed" --argjson e "$escalated" \
  --argjson d "$dismissed" --argjson a "$added" --argjson w "$wall" \
  '{timestamp:$ts,pr_number:$pr,round_number:"arbiter",model:"claude",provider:"local",confirmed:$c,
    escalated:$e,dismissed:$d,added_new:$a,parallel:false,wall_time_ms:$w}')
printf '%s\n' "$rows" >>"$file"
[[ -z $comment ]] || gh pr comment "$pr" --body-file "$comment"
