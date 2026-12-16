# PROTOTYPE, throwaway: How's and Huh's system prompts

Answers "What are How's and Huh's system prompts?" (#12). Never merged; the decision lives in that issue.

- `how.md`, `huh.md`: the system prompts. `{{PROBE_LIST}}` is filled from `probe-list.txt`.
- `cases.jsonl`: the case matrix (Context, task or command, what to watch).
- `run.sh [id-substring]`: runs the cases on the Claude Code Route (hardened `claude -p`, `haiku`, `--effort low`, `--json-schema` for How) and writes `results.md`. `PROMPT_DIR=dir` swaps in other prompt files.
- `results.md`: the last full run.

The user message is the one the core builds: `<context>` (os, shell, answer language, and for How the installed tools), then `<task>`, `<command>`, or an `<exchange>` of `<task>`/`<command>`/`<refinement>` for Revise.

Caveat: cases with a Linux Context ran on macOS, so Claude Code's environment block contradicts the Context in a way real users never see.
