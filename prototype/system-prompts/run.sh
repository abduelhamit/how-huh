#!/usr/bin/env bash
# PROTOTYPE, throwaway: runs the draft How/Huh system prompts over cases.jsonl on the
# Claude Code Route (hardened claude -p, haiku, effort low) and writes results.md.
# Usage: ./run.sh [case-id-substring]
set -euo pipefail
cd "$(dirname "$0")"

probe=$(tr -s ' \n' ' ' < probe-list.txt | sed 's/ $//; s/ /, /g')
schema='{"type":"object","properties":{"command":{"type":"string"}},"required":["command"],"additionalProperties":false}'

# The user message the core would build: Context, then the user's text or the Revise exchange.
user_message() {
  jq -r '
    "<context>\nos: \(.os)\nshell: \(.shell)"
    + "\nanswer language: \((.locale // "C") | split("_")[0] | split(".")[0] | if . == "C" or . == "POSIX" or . == "" then "en" else . end)"
    + (if .cmd == "how" then "\ninstalled tools: \(.tools | join(", "))" else "" end)
    + "\n</context>\n"
    + if .exchange then
        "<exchange>\n" + ([.exchange[] | to_entries[0] | "<\(.key)>\n\(.value)\n</\(.key)>"] | join("\n")) + "\n</exchange>"
      elif .cmd == "how" then "<task>\n\(.text)\n</task>"
      else "<command>\n\(.text)\n</command>" end'
}

out=results.md
echo "# Results ($(date '+%F %T'), $(claude --version))" > "$out"
grep -- "${1:-}" cases.jsonl | while IFS= read -r c; do
  id=$(jq -r .id <<<"$c"); cmd=$(jq -r .cmd <<<"$c")
  msg=$(user_message <<<"$c")
  sys=$(sed "s/{{PROBE_LIST}}/$probe/" "${PROMPT_DIR:-.}/$cmd.md")
  args=(-p --safe-mode --setting-sources user --strict-mcp-config --tools "" --no-session-persistence
        --output-format json --model haiku --effort low --system-prompt "$sys")
  [ "$cmd" = how ] && args+=(--json-schema "$schema")
  start=$(date +%s)
  sh=$(jq -r '.env_shell // .shell' <<<"$c")
  res=$(env -u CLAUDE_CODE_EFFORT_LEVEL CLAUDE_CODE_MAX_RETRIES=2 SHELL="/bin/$sh" claude "${args[@]}" "$msg" </dev/null || true)
  secs=$(( $(date +%s) - start ))
  if [ "$cmd" = how ]; then
    answer=$(jq -r 'if .is_error then "ERROR: \(.result)" elif .structured_output then "`\(.structured_output.command)`" else "NO structured_output; result: \(.result)" end' <<<"$res")
  else
    answer=$(jq -r 'if .is_error then "ERROR: \(.result)" else .result end' <<<"$res")
  fi
  printf '\n## %s (%ss)\n\n**Watch:** %s\n\n```\n%s\n```\n\n%s\n' "$id" "$secs" "$(jq -r .watch <<<"$c")" "$msg" "$answer" >> "$out"
  echo "done: $id"
done
