**SHA-256 repo**: object IDs are 64 hex characters. An action with its own checkout (e.g. `golang/govulncheck-action`) or a tool that assumes 40-character SHAs fails; check out with `actions/checkout@v7` first.

**Spec**: `docs/spec.md` is the behavior spec for How and Huh; a change to that behavior updates it in the same diff.

## Agent skills

### Issue tracker

Issues live in GitHub Issues for abduelhamit/how-huh, managed with the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

The five default triage labels (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`), used as-is. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.
