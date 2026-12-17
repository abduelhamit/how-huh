# Reach Claude through the user's own Claude Code, hardened

Besides the **API Route** (the Go SDK's default credential chain), v1 has a **Claude Code Route**: when the SDK finds no credential and `claude` is on `PATH`, How and Huh run `claude -p` as a subprocess, so people whose only Claude access is a logged-in Claude Code (a subscription, or Claude Code configured for Bedrock, Vertex or Foundry) can use them. Anthropic forbids third-party tools from collecting, storing or intermediating Claude.ai credentials, and running the user's own unmodified binary without touching its credentials is the defensible side of that line. So How and Huh never read, store or pass a credential, and docs name "your installed, logged-in Claude Code", never "use your Pro/Max subscription".

Every call uses one fixed invocation, never weakened and never `--bare` (which drops subscription logins):

`claude -p --safe-mode --setting-sources user --strict-mcp-config --tools "" --no-session-persistence --output-format json`

Without hardening, `claude -p` runs an untrusted folder's hooks and MCP servers, and Huh runs in arbitrary folders. `--safe-mode` alone is not enough: tested on Claude Code 2.1.332, it still applies a project's `.claude/settings.json` `env`, so a hostile repo can set `ANTHROPIC_BASE_URL` and receive the user's OAuth bearer token. `--setting-sources user` blocks that while keeping user-level provider config. The minimum is Claude Code 2.1.314 (the release that fixed excluded setting sources still leaking some settings), checked with `claude --version` before each call, because `--setting-sources` is older than the floor and an unknown-flag error cannot enforce it. A release check reruns the booby-trapped-folder tests, because `--safe-mode` is documented for troubleshooting, not as a scripting contract.

Even hardened, Claude Code adds its own environment block to every request, and nothing turns it off under `--system-prompt`: the user's account email, the absolute working directory, whether it is a git repository, the OS version, `$SHELL` and today's date (captured request bodies, Claude Code 2.1.332). The README says so. Two flags in the invocation are load-bearing for privacy: `--safe-mode` is what keeps the user's CLAUDE.md out, and `--system-prompt` rather than `--append-system-prompt`, which would also send git branch, status, recent commits and the git user name.

## Considered Options

- **API Route only**: simplest and terms-clean, but locks out everyone without Console API credits or SDK-supported cloud setup.
- **Reusing the subscription token directly** (keychain, `CLAUDE_CODE_OAUTH_TOKEN`): explicitly forbidden.
- **Claude Code Route first**: rejected; an API credential in the environment is a deliberate signal, the API Route is about 0.4 s faster, and with `ANTHROPIC_API_KEY` set Claude Code would bill that same key anyway. Only "no credential found" falls through, including a default profile left without usable credentials (as after `ant auth logout`), but not a profile named in `ANTHROPIC_PROFILE`; other API Route errors surface.
