# v1 spec: How and Huh

Spec for v1, assembled from the closed tickets of [Wayfinder: how-huh v1 spec](https://github.com/abduelhamit/how-huh/issues/1). Each decision links to the ticket that holds its reasoning. Vocabulary follows `GLOSSARY.md` (**How**, **Huh**, **Backend**, **Route**, **API Route**, **Claude Code Route**, **Shell wrapper**, **Context**). The **Claude Code Route** follows ADR `docs/adr/0001-claude-code-route.md`.

## Problem Statement

`gh copilot suggest` and `gh copilot explain` are deprecated. People used them to turn "what I want to do" into a shell command, and to understand a command they found or inherited. There's no replacement that runs in the terminal, uses Claude, and works with a credential the user already has. The available alternatives are small, single-purpose AI CLIs: they want their own key and config, they don't know the user's shell or OS, and they either just print text or run the command blindly.

## Solution

Two standalone commands, shipped together as the open-source package `how-huh` (MIT):

- **How** takes a plain-language task and answers with one shell command, written for the user's OS and shell. It then offers a menu: **Run it**, **Copy to clipboard**, **Revise**, **Explain (Huh)**, **Cancel**. When piped or captured, it prints just the command. With the optional **Shell wrapper**, **Run it** becomes **Put on prompt**: the command lands in the user's prompt buffer to edit and run there.
- **Huh** takes a shell command and answers with a short plain-language explanation, rendered as markdown in the terminal.

Both reach Claude with no configuration. They use the **API Route** when the Anthropic Go SDK finds a credential, else the **Claude Code Route** through the user's own installed, logged-in Claude Code. They never store a credential. They send only a small, documented **Context**, use Haiku at high effort for accuracy, and fail with up to three lines that say what went wrong and what to do next. Users install them from a Homebrew tap, GitHub Releases or `go install`. On its first interactive run, How offers once to set up its Shell wrapper.

## User Stories

### Asking How

1. As a terminal user, I want to run `how "find files over 100 MB"` and get one command for my OS and shell, so that I don't have to look up flags.
2. As a terminal user, I want to run bare `how` and type my task at a prompt, so that I never have to think about quoting.
3. As a terminal user, I want to pipe a task into How (`pbpaste | how`) and get only the command back, so that I can use How in scripts.
4. As a terminal user, I want How to see the command before anything runs, so that nothing runs that I haven't read.
5. As a terminal user, I want **Run it** to run the command and report its exit code, so that I can do a one-off task without copying.
6. As a terminal user, I want **Copy to clipboard**, so that I can paste the command somewhere else.
7. As a terminal user, I want **Revise** to ask "What should change?" and answer again with every earlier refinement kept, so that I can steer the command without starting over.
8. As a terminal user, I want **Explain (Huh)** to show Huh's explanation of the command inline and then show the menu again, so that I understand it before I run it.
9. As a terminal user, I want **Cancel**, Esc or Ctrl-C to run nothing and exit with 130, so that backing out is always safe.
10. As a terminal user, I want a failed **Revise** or **Explain (Huh)** to show the error and return me to the menu with the last good command, so that one failure doesn't lose my answer.
11. As a user with `fd`, `rg` or `jq` installed, I want How to prefer them over base tools when they fit, so that the command matches how I work.
12. As a macOS user, I want BSD syntax (`sed -i ''`, `stat -f`), and as a Linux user, GNU syntax, so that the command runs as written.
13. As a fish user, I want commands in fish syntax, so that I don't have to translate them.
14. As a user of an unusual shell (`sh`, `nu`), I want POSIX sh commands, so that I still get something that runs.
15. As a terminal user, I want missing values shown as UPPER_CASE placeholders (`tail -n 50 -f LOG_FILE`), not `<file>`, so that a placeholder can't silently become a redirection.
16. As a terminal user, I want How to say "Claude gave no command for that." when my request isn't a shell task, so that I'm never handed a made-up command.
17. As a terminal user, I want How to use a tool the task needs even when it isn't installed, without installing it, so that the answer stays one command and I stay in control of my machine.
18. As a terminal user, I want `sudo` only when the command needs it, so that I'm not trained to run everything as root.

### Shell wrapper

19. As a zsh, bash ≥ 4.4 or fish user, I want How to offer the Shell wrapper once, on its first interactive run, so that I get **Put on prompt** without reading setup docs.
20. As a user who accepted the offer, I want to be told which file and line were written and how to remove it, so that I stay in control of my rc files.
21. As a user who declined, or whose write failed, I want to be told the exact line and file to add later, so that I can set it up by hand.
22. As a user, I want the offer never to repeat once it has been shown, whatever I answered, so that How doesn't nag.
23. As a user whose first run fails or is canceled, I want the offer made anyway, before the task prompt, so that a bad first run doesn't cost me the wrapper.
24. As a wrapper user, I want **Put on prompt** to place the command in my prompt buffer, so that I can edit it, and so that `cd` and `export` take effect in my shell.
25. As a wrapper user, I want `how … | pbcopy` to keep printing the bare command, so that the wrapper doesn't break pipes.
26. As a wrapper user, I want How's exit status passed through, so that `&&` chains still work.
27. As a zsh wrapper user, I want `?` and `*` in an unquoted task to work, so that `how what is my ip?` doesn't fail with `no matches found`.
28. As a bash 3.2 user (macOS default), I want How to work without a wrapper and still offer **Run it**, so that an old bash isn't an error; the README suggests a newer bash.
29. As a user who upgrades How, I want the wrapper code to come from the new binary at shell start, so that upgrades need no rc rewrite.
30. As a user who wants the wrapper later or in another shell, I want `how --shell-init <shell>` and a README section with the line for each shell, so that I can install it myself.

### Asking Huh

31. As a terminal user, I want to run `huh 'find . -name "*.log" | xargs rm'` and get one summary sentence and then a bullet per part, so that I understand the command quickly.
32. As a terminal user, I want to run bare `huh` and paste a command at a prompt, so that I don't have to quote it.
33. As a terminal user, I want to pipe a multi-line command into Huh (`pbpaste | huh`) and have it explained as a whole, so that scripts and long commands work too.
34. As a terminal user, I want a closing sentence when a command deletes or overwrites data, needs privileges, or behaves differently on my OS or shell, so that I see the risk.
35. As a terminal user, I want the closing sentence to give a corrected command when the original won't work on my machine, so that I can fix it right away.
36. As a terminal user, I want no headings, tables, tips or closing offers, so that the answer is short and to the point.
37. As a terminal user, I want a spinner while Huh waits and nicely rendered markdown that matches my terminal's dark or light background, so that the answer is easy to read.
38. As a terminal user, I want `GLAMOUR_STYLE` to override the style, and `NO_COLOR` to turn off color, so that I can adapt the output.
39. As a terminal user, I want `huh … | less` or `> file` to get raw markdown without ANSI codes, so that the output is clean to save or page.
40. As a terminal user, I want Huh to say in one sentence when my input isn't a command, and to suggest `how` when it reads like a task, so that I'm pointed to the right tool.
41. As a terminal user, I want a cut-off explanation shown with a note `(explanation cut off)` and exit 1, so that I get what there is and know it's incomplete.

### Input rules (How and Huh)

42. As a terminal user, I want arguments joined with single spaces, and stdin ignored when I give arguments, so that both commands behave predictably.
43. As a terminal user, I want empty or whitespace-only input to print usage and exit 2 without calling Claude, so that a typo doesn't cost tokens.
44. As a terminal user, I want Esc or Ctrl-C at the input prompt to exit 130 with no output, so that I can back out.
45. As a terminal user, I want `--help` to show quoted examples (double quotes for How, single quotes for Huh) and to mention running the command bare, so that I avoid shell quoting traps.
46. As a terminal user, I want `--version` on both commands, so that I can report bugs precisely.

### Language

47. As a German-speaking user with `LANG=de_DE.UTF-8`, I want Huh's explanations in German, so that I read them in my own language.
48. As a user, I want foreign words inside a command never to change the answer language, so that `echo "Hallo Welt"` is still explained in my language.
49. As a user with no usable locale (`C`, `POSIX`, unset), I want English answers, so that the default is predictable.

### Reaching Claude

50. As a user with `ANTHROPIC_API_KEY` set, I want How and Huh to work with no further setup, so that I can start right away.
51. As a user who ran `ant auth login`, or who uses a profile or WIF, I want How and Huh to pick that credential up, so that I don't have to keep a raw key around.
52. As a user behind an organization's LLM gateway (`ANTHROPIC_BASE_URL` + `ANTHROPIC_AUTH_TOKEN`), I want How and Huh to go through it, so that I can use them at work.
53. As a user whose only Claude access is my installed, logged-in Claude Code, I want How and Huh to use it, so that I don't need a separate API account.
54. As a user whose only access is through a cloud provider (Bedrock, Vertex, Foundry), I want to configure Claude Code for it and have How and Huh use that, so that I'm not locked out.
55. As a user with both an API credential and Claude Code, I want the API credential to win automatically, so that I get the faster Route with no settings.
56. As a user who'd rather use Claude Code even though an API credential exists, I want the README to tell me to unset `ANTHROPIC_API_KEY` or log out of `ant`, so that I know how to switch.
57. As a user with neither Route, I want a message listing the three setups and the README Setup link, so that I know what to do.
58. As a user with Claude Code older than 2.1.314, I want a message naming my version and telling me to run `claude update` or set `ANTHROPIC_API_KEY`, so that I can fix it.
59. As a user whose Claude Code isn't logged in, I want Claude Code's own error shown verbatim plus a next step, so that I see the real cause.
60. As a user on a gateway or cloud account that only allows certain models, I want `HOWHUH_MODEL` to pick the model, so that How and Huh work with my account.
61. As a user with a bad `HOWHUH_MODEL`, I want an error that names the value and tells me to unset it or pick another, so that I can fix the setting.
62. As a user who wants cheaper and faster, or more careful, answers, I want `HOWHUH_EFFORT` to set the reasoning effort, so that I choose the trade-off.
63. As a user, I want How and Huh never to ask for, store or read a credential, so that adopting them adds no new secret to protect.
64. As a user running Huh inside an untrusted repo, I want the Claude Code Route to ignore that repo's hooks, MCP servers, CLAUDE.md and settings `env`, so that a hostile folder can't run code or redirect my login token.
65. As a user, I want my own Claude Code default model (say, Opus) not to apply, so that How and Huh stay fast and cheap.
66. As a user on a dead network, I want the Claude Code Route to fail in seconds rather than minutes, so that I'm not left waiting.
67. As a user, I want Ctrl-C to abort a hung request while the spinner runs, so that I'm never stuck.

### Privacy and disclosure

68. As a privacy-minded user, I want a README section, "What How and Huh send", listing the Context, so that I know what leaves my machine.
69. As a privacy-minded user, I want How and Huh never to send my cwd, shell history, file listings or git state, so that secrets in them stay local.
70. As a Claude Code Route user, I want the README to say that Claude Code itself adds my cwd, account email, OS version and date, and that How and Huh can't turn that off, so that I can choose the Route knowingly.

### Installing

71. As a macOS user, I want `brew install abduelhamit/tap/how-huh` to install both commands without Gatekeeper prompts, so that installing is one line.
72. As a Go developer, I want `go install github.com/abduelhamit/how-huh/cmd/how@latest` (and `cmd/huh`), so that I can install from source.
73. As a Linux user without Homebrew, I want a `.tar.gz` per OS and architecture with `checksums.txt` that I can verify with `gh attestation verify`, so that I can trust the binary.
74. As a user, I want one package and one version for both commands, so that they never drift apart.

### Maintaining

75. As the maintainer, I want to cut a release by pushing a `vX.Y.Z` tag from `main`, so that releasing takes one step.
76. As the maintainer, I want the release workflow to build, checksum, attest, publish and bump the tap formula, so that every channel updates together.
77. As the maintainer, I want an eval workflow I can dispatch by hand on Linux and macOS runners, so that I can check answer quality before releases that touch prompts, the Context, the model ID or Claude Code compatibility.
78. As the maintainer, I want the eval report to list each failing case with its Route, run, answer and reason, plus a separate drift section, so that I can see what regressed.
79. As the maintainer, I want to turn any real bad answer into a new eval case, so that the check grows where it matters.
80. As the maintainer, I want Dependabot and `govulncheck` in CI, so that I know when a vulnerability triggers a release.
81. As a contributor, I want ordinary PR tests that need no secrets, so that fork PRs run the whole plumbing suite.
82. As a future contributor adding a second **Backend**, I want to write one adapter behind `Ask`, so that adding it doesn't redesign the CLI surface or config.

## Implementation Decisions

### Packaging and CLI surface

- One Go module, `github.com/abduelhamit/how-huh`, with two binaries, `how` and `huh`, and a shared core ([Which channels does v1 ship through, under which package names?](https://github.com/abduelhamit/how-huh/issues/9)). Platforms: macOS and Linux, amd64 and arm64. Shells: zsh, bash and fish. Stack: the official Anthropic Go SDK and the Charm libraries (huh forms, lipgloss, glamour).
- CLI surface, in full:
  - `how [task…]` and `huh [command…]`
  - `--help` and `--version` on both
  - `how --shell-init zsh|bash|fish`; any other value is a usage error (exit 2)
  - There are no subcommands, because the arguments are free text. There's no `--model`, `--debug`, `--raw`, `--color`, config file or Backend selection.
- Environment variables owned by How and Huh:
  - `HOWHUH_MODEL`: the model override, shared by both and passed verbatim to whichever Route runs.
  - `HOWHUH_EFFORT`: the effort override, the same way.
  - `HOWHUH_WRAPPER=<shell>`: set only by the Shell wrapper, for one call.
- Environment variables they read: `NO_COLOR`, `GLAMOUR_STYLE`, `LC_ALL`, `LC_MESSAGES`, `LANG`, `SHELL`, `XDG_STATE_HOME`, `XDG_CONFIG_HOME` and `ZDOTDIR`, plus whatever the SDK's credential chain reads.
- Exit codes ([What do How and Huh say when a request can't be answered?](https://github.com/abduelhamit/how-huh/issues/11)):

  | Code | When |
  |---|---|
  | 0 | success |
  | 1 | every failure: no Route, a Backend error, the network, a refusal, no command |
  | 2 | usage error, including empty input |
  | 130 | Ctrl-C, Esc or Cancel |

- Versioning: one SemVer version for both binaries, starting at `v0.1.0`. `--version` reads `debug.ReadBuildInfo`, with an ldflags override for builds without git metadata.

### Input rules (shared by How and Huh)

From [What does How accept as its task?](https://github.com/abduelhamit/how-huh/issues/14), which amended [How does Huh present its explanation?](https://github.com/abduelhamit/how-huh/issues/5):

- **Arguments**: joined with single spaces. When arguments are given, stdin is ignored.
- **No arguments and a piped stdin**: the input is read from stdin, with surrounding whitespace trimmed. Multi-line input is explained as a whole.
- **No arguments and stdin on a TTY**: a one-line text input on stderr. How asks "What do you want to do?", Huh asks "Which command should I explain?". Whether the prompt shows depends on stdin alone, so `how | pbcopy` asks and then prints the bare command.
- **Empty or whitespace-only input**, from any source: usage on stderr, exit 2, no Backend call.
- **Esc or Ctrl-C at the prompt**: exit 130, no output.
- **Calling `claude`**: How and Huh never pass their own stdin to the `claude` subprocess (nil `Stdin`, which Go maps to `/dev/null`). Otherwise `claude -p` waits for 3 s and warns.

### How's output mode and menu

From [What does How do after it answers?](https://github.com/abduelhamit/how-huh/issues/4), [How do users install How's shell wrapper, per shell?](https://github.com/abduelhamit/how-huh/issues/10) and [What does How accept as its task?](https://github.com/abduelhamit/how-huh/issues/14):

- The menu shows only when stdin is a TTY **and** either stdout is a TTY or `HOWHUH_WRAPPER` is set. Otherwise How prints the bare command to stdout, unstyled. How never opens `/dev/tty`.
- The menu renders on **stderr**, so stdout stays free for the wrapper.
  1. **Run it**, or **Put on prompt** when `HOWHUH_WRAPPER` is set:
     - **Run it** runs the command in a child `$SHELL -c` with inherited stdio, then reports its exit code. A `cd` or `export` doesn't reach the user's shell, and the command isn't added to history. Both are accepted.
     - **Put on prompt** writes only the command to stdout and exits 0.
  2. **Copy to clipboard**.
  3. **Revise**: asks "What should change?", sends the whole exchange again and shows the menu with the new command.
  4. **Explain (Huh)**: renders Huh's explanation of the current command on stderr, then shows the menu again. The explanation never becomes part of a later Revise exchange.
  5. **Cancel**, Esc or Ctrl-C: exit 130, runs nothing.
- With `HOWHUH_WRAPPER` set, stdout carries only the chosen command. Everything else goes to stderr: `--help`, `--version`, errors, and the output of Copy, Revise and Explain.
- If Revise or Explain fails, How shows the error in the usual shape and returns to the menu with the last good command. Only a failure of the first request exits 1.
- There's no destructive-command warning, neither from the model nor from a local rule. Showing the command before anything runs is the safety measure.

### Huh's presentation

From [How does Huh present its explanation?](https://github.com/abduelhamit/how-huh/issues/5):

- No streaming. While waiting, a spinner shows on stderr (only when stderr is a TTY). Then the whole answer is rendered with glamour, on stdout, or on stderr inside How's menu.
- The dark or light style is auto-detected from the terminal background, and `GLAMOUR_STYLE` overrides it. `NO_COLOR` on a TTY selects glamour's no-color style. When stdout isn't a TTY, Huh prints the Backend's raw markdown with no ANSI codes.
- There's one verbosity and no switch.
- Cut off at `max_tokens`: Huh shows the partial explanation, adds a dim stderr note `(explanation cut off)` and exits 1.

### Context

From [What context do How and Huh send to the Backend?](https://github.com/abduelhamit/how-huh/issues/6), as amended by [What are How's and Huh's system prompts?](https://github.com/abduelhamit/how-huh/issues/12):

| Item | How | Huh |
|---|---|---|
| `os`: the OS and version; on Linux, the distro and version from `/etc/os-release` | ✓ | ✓ |
| `shell`: `HOWHUH_WRAPPER` if set, else the basename of `$SHELL`; unknown shells are sent as-is | ✓ | `$SHELL`, except Explain (Huh) from How's menu, which sends How's Context shell |
| `answer language`: the language part of the first non-empty `LC_ALL` / `LC_MESSAGES` / `LANG` (`de_DE.UTF-8` → `de`); `en` when unset, `C` or `POSIX`, so the line is always present | ✓ | ✓ |
| `installed tools`: the tools found on `PATH` from the fixed probe list | ✓ | ✗ |

- **Probe list** (45 tools, a fixed list in code; users can't extend it in v1): `rg fd bat eza fzf tree jq yq sd watch pv parallel gsed gawk gdate gfind ggrep gxargs gtimeout curl wget rsync brew apt dnf pacman zypper apk nix flatpak snap git gh docker podman kubectl python3 node ffmpeg magick convert exiftool 7z zstd xclip xsel wl-copy`. The same Go list fills How's system prompt, so "not found" means "not installed".
- **Never sent**: the cwd, shell history, file listings, git state or the date. There's no off switch, because nothing in the Context is sensitive.
- **Inherited `CLAUDE_CODE_*` variables** (when How runs inside a Claude Code session) aren't stripped, because Bedrock and Vertex config lives in them. The exceptions are listed under the Claude Code Route below. This gets a `shortcut:` comment in code.

### Prompts and user message

From [What are How's and Huh's system prompts?](https://github.com/abduelhamit/how-huh/issues/12):

- The core owns the prompts. They go into the build unchanged: [`how.md`](https://github.com/abduelhamit/how-huh/blob/3fc46e9/prototype/system-prompts/how.md) and [`huh.md`](https://github.com/abduelhamit/how-huh/blob/3fc46e9/prototype/system-prompts/huh.md) at commit `3fc46e9` on `prototype/system-prompts`. How's `{{PROBE_LIST}}` placeholder is filled from the probe list.
- In short, How's prompt asks for:
  - the Context shell's syntax (POSIX sh if the shell is unknown) and the Context OS's base tools
  - a found extra tool over a base tool whenever it fits
  - a tool the task needs, even when it's missing, never installed
  - one line
  - UPPER_CASE placeholders
  - no comments or `echo`
  - `sudo` only when required
  - an empty `command` when no shell command can do the task
- In short, Huh's prompt asks for:
  - one summary sentence, then a bullet per part in order
  - at most one closing sentence, only for data loss, privileges or an OS or shell difference, which gives the corrected command when the original won't work on this machine
  - no headings, tables, preamble or tips
  - for a non-command input, one sentence, suggesting `how` when it reads like a task
- Both prompts say that `<context>` is the only true description of the machine. The wording stays generic and never names Claude Code's environment block.
- The core builds one user message, identical on both Routes (shape from the prototype):

  ```
  <context>
  os: macOS 15.5
  shell: zsh
  answer language: de
  installed tools: rg, fd, brew      ← How only
  </context>
  <task>…</task>                      ← Huh sends <command>…</command>
  ```

  For Revise, an `<exchange>` replaces `<task>`. It holds the original `<task>`, then each `<command>` and `<refinement>` in order, flattened into this single user message.

### Backend boundary

From [What is the Backend boundary's shape and configuration?](https://github.com/abduelhamit/how-huh/issues/7):

- A **Backend** has one call: `Ask(ctx, system, user string, schema) (string, error)`. The core writes both strings, and the Backend only transports them. Adding a second Backend means one new adapter and, later, an additive `backend` setting. v1 has no Backend selection.
- How passes this schema (from the prototype) and reads `command`:

  ```json
  {"type":"object","properties":{"command":{"type":"string"}},"required":["command"],"additionalProperties":false}
  ```

  There's no rationale or reason field: Explain (Huh) covers the why, and an empty string means "no command".
- Huh passes a nil schema and gets markdown text back. Explain (Huh) from How's menu makes the same call as a standalone `huh`.
- **Model**: Haiku by default, always passed explicitly, so a user's own Claude Code default never applies. Both Routes use `claude-haiku-5-5`. `HOWHUH_MODEL` overrides the model, verbatim, on either Route. There's no fallback to `ANTHROPIC_MODEL`.
- **Effort**: `high` for any model, as Haiku at `low` guessed wrong facts in the eval. `HOWHUH_EFFORT` overrides it, verbatim, on either Route; there's no validation, as a bad value fails on either Route (see the Claude Code Route's result mapping). There's no thinking setting. The eval's grader is pinned to `low`.

### Claude Backend and Route selection

From [Which Claude auth path does v1 support?](https://github.com/abduelhamit/how-huh/issues/3) and ADR 0001:

- **Selection**, automatic, with no override:
  1. Use the **API Route** if the SDK's default credential chain yields a credential.
  2. Otherwise use the **Claude Code Route** if `claude` is on `PATH`.
  3. Otherwise fail with the "no Route" error.

  Only "no credential found" falls through to step 2. Every other API Route failure surfaces as is. `shortcut:` the detection matches the SDK's error text "no Anthropic credentials found", because `NoCredentialsError` isn't exported (anthropic-sdk-go `internal/auth`). Upgrade once upstream exports it.
- **API Route**: `anthropic.NewClient()` with no credential option. That covers `ANTHROPIC_API_KEY`, gateways (`ANTHROPIC_AUTH_TOKEN` + `ANTHROPIC_BASE_URL`), `ant auth login` / `ANTHROPIC_PROFILE` and WIF.
  - How uses `OutputConfig.Format` (anthropic-sdk-go v2.23+), and every call sets `OutputConfig.Effort` as above.
  - On a 400 "This model does not support the effort parameter" (an overridden older model), the call is retried once without effort. `shortcut:` the detection matches error text.
  - The SDK's default retries apply (2).
  - The SDK's cloud-provider packages are not used.
- **Claude Code Route**: the user's own `claude` binary, called with exactly:

  `claude -p --safe-mode --setting-sources user --strict-mcp-config --tools "" --no-session-persistence --output-format json --model <model> --effort <effort> --system-prompt <system> [--json-schema <schema>] <user message>`

  - Never `--bare` (it drops subscription logins), never `--append-system-prompt` (it adds git status and the git user name), and never weakened.
  - Before each call, `claude --version` is checked against the minimum, **2.1.314** (about 10 ms). Below the minimum, or with unparsable output, the call fails and doesn't fall back.
  - Subprocess env: inherited, with `CLAUDE_CODE_MAX_RETRIES=2` forced and `CLAUDE_CODE_EFFORT_LEVEL` removed (it overrides `--effort`).
  - **Result mapping**:
    - `is_error: true`: a failure. Branch on the field, not on `subtype`, which says `success` even on failures. Don't match message text.
    - How takes `structured_output.command`. A missing `structured_output` means "no command", even on exit 0 with `is_error: false`.
    - Huh takes `result`.
    - If stdout isn't JSON, the error carries the subprocess's stderr and exit code.
    - Otherwise any stderr is a failure carrying it, even with `is_error: false`: Claude Code warns there and answers anyway, as for an unknown `--effort`.
- How and Huh never prompt for, read, store or pass a credential. All user-facing text says "your installed, logged-in Claude Code" and never names a subscription plan.

### Errors

From [What do How and Huh say when a request can't be answered?](https://github.com/abduelhamit/how-huh/issues/11):

- **Shape**: up to three lines on stderr.
  1. What failed, prefixed `how:` or `huh:`, naming the Route as "Claude Code" or "the Anthropic API".
  2. The underlying error, verbatim and indented.
  3. The next step.
- **Styling**: on a TTY, lipgloss renders on stderr: the prefix in bold red, line 2 dim, commands bold. Plain text when stderr isn't a TTY or `NO_COLOR` is set.
- Messages are English only.
- **Cases**:

  | Case | Line 1 | Line 2 | Next step |
  |---|---|---|---|
  | No Route | `found no way to reach Claude.` | — | a list: set `ANTHROPIC_API_KEY` (console.anthropic.com); run `ant auth login`; install Claude Code 2.1.314 or later and log in. Then `See https://github.com/abduelhamit/how-huh#setup`, the only URL in any message |
  | Claude Code too old or unparsable | `Claude Code <version> is too old; How and Huh need 2.1.314 or later.` | the raw output, if unparsable | ``Run `claude update`, or set ANTHROPIC_API_KEY.`` |
  | Claude Code `is_error`, or stderr | `couldn't get an answer from Claude Code.` | `result` verbatim, or stderr and exit code if the output isn't JSON, or stderr on an otherwise successful run | ``Check that `claude` works on its own, or set ANTHROPIC_API_KEY to use the Anthropic API instead.`` |
  | API Route 404 `not_found_error` | `couldn't get an answer from the Anthropic API.` | the SDK message | with `HOWHUH_MODEL` set: ``HOWHUH_MODEL is `x`; unset it or pick a model your credential can use.``; unset: `Set HOWHUH_MODEL to a model your account or gateway allows.` |
  | Any other API Route error (bad key, credits, 5xx, network, a gateway rejecting structured outputs) | same as the previous row | the SDK message | none: the API's own message says what to fix |
  | How: no command (a refusal, missing `structured_output`, a `max_tokens` cutoff, an empty `command`) | `Claude gave no command for that.` | the model's text, if any (`result`, or `stop_details.explanation`) | `Try rephrasing the task.` |
  | Huh: no explanation (a refusal or an empty answer) | `Claude gave no explanation for that.` | the model's text, if any | `Try rephrasing the task.` |

- No overall deadline: a hung connection waits for Ctrl-C while the spinner runs.

### Shell wrapper

From [How do users install How's shell wrapper, per shell?](https://github.com/abduelhamit/how-huh/issues/10):

- **The offer**: a one-time `[Y/n]` that How makes on its first **interactive** run (stdin and stdout are TTYs), as soon as it accepts its arguments and before the task prompt and the request, when the target shell is supported (zsh, bash ≥ 4.4, fish) and the wrapper isn't already active. `--help`, `--version` and `--shell-init` don't ask.
  - Skipped without a TTY or in an unsupported shell. In those cases it comes back on a later run.
  - Esc or Ctrl-C at the offer prints the "Skipped" message and ends How with 130.
  - Once shown, a marker under `${XDG_STATE_HOME:-~/.local/state}/how-huh/` suppresses it forever, whatever the answer, Esc and Ctrl-C included. A failed marker write is ignored.
- **Target shell**: the parent process name if it is zsh, bash or fish, else the basename of `$SHELL` if it is one of the three, else no offer.
- **What setup writes**:

  | Shell | Where | Line |
  |---|---|---|
  | zsh | appended to `${ZDOTDIR:-$HOME}/.zshrc` | `command -v how >/dev/null && eval "$(how --shell-init zsh)"  # how-huh shell wrapper` |
  | bash | appended to `~/.bashrc` (macOS too) | the same line, with `bash` |
  | fish | the file `${XDG_CONFIG_HOME:-~/.config}/fish/conf.d/how-huh.fish` | `command -q how; and how --shell-init fish \| source` |

- **Messages**:
  - Yes: the file and line written, "open a new shell (or source the file)" and "to remove it, delete that line".
  - No, or a failed write: "Skipped. To add it later, put `<line>` in `<file>`.", plus the error if the write failed.
- **Protocol**:
  - The wrapper sets `HOWHUH_WRAPPER=<shell>` as a prefix assignment, for one call.
  - It captures How's stdout only when its own stdout is a TTY (`[ -t 1 ]`); otherwise it calls the binary directly.
  - It fills the prompt only on exit 0 with non-empty output, and passes the exit status through.
- **Per shell**:
  - **zsh**: a function that calls `print -z -- "$cmd"`, plus `alias how='noglob how'`.
  - **bash ≥ 4.4**: `read -e -r -i "$cmd" -p "${PS1@P}"`, then on Enter `history -s "$cmd"; eval "$cmd"` in the current shell. Ctrl-C runs nothing and leaves the terminal sane. Known differences: `declare` and `local` stay function-local, and it's a readline line, not the real prompt.
  - **bash < 4.4**: `--shell-init bash` checks `BASH_VERSINFO` and defines nothing, and the offer is skipped.
  - **fish**: a function that calls `commandline -r -- $cmd`. No version floor; fish 3.4.0 has a known regression, fixed in 3.4.1, which the README notes.
- No channel can run setup, so there's no install or uninstall command. The Homebrew caveats print one line pointing to the README's "Shell wrapper" section.

### Distribution and releases

From [Which channels does v1 ship through, under which package names?](https://github.com/abduelhamit/how-huh/issues/9):

- **Channels**:
  - GitHub Releases: `how-huh_<version>_<os>_<arch>.tar.gz`, with both binaries in each archive.
  - A source-built formula in `abduelhamit/homebrew-tap`: `depends_on "go" => :build`, version set through ldflags, no dependency on Claude Code, and a `test do` that runs `how --version` offline.
  - `go install` for `./cmd/how` and `./cmd/huh`.
- **Release workflow**: triggered by a `vX.Y.Z` tag that the maintainer pushes by hand from `main`.
  - `goreleaser-action` builds the archives, writes `checksums.txt` and a changelog from the commits, and publishes the GitHub Release.
  - `actions/attest` attests the checksums.
  - A job bumps the tap formula, using a PAT with write access to the tap.
  - No cosign and no release bot.
- **Release triggers**, on demand: a user-visible fix or feature; a model ID change; a Claude Code compatibility change; a reachable vulnerability. Dependabot (Go modules and Actions) and `govulncheck` run in CI.
- **`v1.0.0`** comes when three things hold: this spec is implemented, the eval passes, and the latest `v0.x` has gone a while without a CLI-surface change. After that, a breaking change (to the CLI surface, the env vars, a dropped Route or shell) means `/v2`.
- **README sections**:
  - Install: shows the fully qualified tap form.
  - Setup: the three options in precedence order, plus the rule "an API credential wins; Claude Code is used only when none is found".
  - What How and Huh send.
  - Shell wrapper.
  - Quoting:
    - Apostrophes break every shell.
    - zsh without the wrapper fails on `?` and `*`.
    - bash silently swaps in a matching file name.
    - fish fails on an unmatched `*`, and before 4.0 on `?` too.
    - The fix for every case: quote the input, or run the command bare. Pipe multi-line commands into Huh.
  - Troubleshooting, with three entries:
    - A gateway rejecting structured outputs breaks How but not Huh.
    - `HOWHUH_MODEL`.
    - To use Claude Code while an API credential exists, unset `ANTHROPIC_API_KEY` or log out of `ant`.
  - The maintainer release checklist.

## Testing Decisions

- **What makes a good test**: see `CODING_STANDARDS.md`.
- **Seam 1, the shared core**: tests run the core with a **fake Backend** behind `Ask` (recording the `system`, `user` and `schema` it receives and returning scripted answers or errors), an injected **Context**, injected terminal facts (which streams are TTYs) and an injected env. The menu and prompts are driven by scripted keystrokes. This seam covers:
  - input rules: arguments vs stdin, empty input, Esc and Ctrl-C at the prompt
  - output mode: menu vs bare command, with and without `HOWHUH_WRAPPER`
  - stdout cleanliness under the wrapper
  - each menu action, including Revise building the `<exchange>` and Explain (Huh) staying out of it
  - menu errors returning to the menu
  - no-command handling from an empty `command`
  - the `<context>` user message, including the answer-language fallback and Explain (Huh) sending How's shell
  - error shapes and exit codes
  - Huh's raw-vs-rendered output and the `max_tokens` note
  - the wrapper offer: when it's made or skipped, the marker, the lines and files written
  - `--shell-init` argument validation
- **Seam 2, the Claude Backend's outer edges**: the Claude Backend is tested only through what it touches outside the process.
  - A **stub `claude`** script on `PATH` records argv, env and stdin, and replies with canned `--version` output and JSON. It covers:
    - the exact hardened invocation
    - `CLAUDE_CODE_MAX_RETRIES=2` and the removed `CLAUDE_CODE_EFFORT_LEVEL`
    - stdin not passed through
    - the version floor (too old, unparsable)
    - `is_error` mapping
    - a missing `structured_output` on exit 0 meaning "no command"
    - output that isn't JSON
    - stderr failing an otherwise successful run
  - A **stub HTTP server** reached through `ANTHROPIC_BASE_URL` (with a dummy key) covers the API Route:
    - the request's model, effort and output format, and their `HOWHUH_` overrides
    - the 404 `HOWHUH_MODEL` hint
    - the effort-unsupported retry
    - refusal and `stop_details` mapping
  - **Route selection** is tested by toggling the credential env and the stub's presence on `PATH`: API first, else Claude Code, else the "no Route" error; a non-"no credential" API failure doesn't fall through.
- **Shell wrapper in real shells**: PR tests start zsh, bash ≥ 4.4 and fish in tmux, source `how --shell-init <shell>` with a fake `how` on `PATH`, and check the result with `send-keys` and `capture-pane`. They check that:
  - the command lands on the prompt
  - exit status and non-TTY passthrough hold
  - zsh's `noglob` works
  - Ctrl-C at bash's prefilled line runs nothing
  - bash < 4.4 defines nothing

  This is the method [How do users install How's shell wrapper, per shell?](https://github.com/abduelhamit/how-huh/issues/10) used by hand, in Docker.
- **Quality check (eval)**, from [How is answer quality checked before a release?](https://github.com/abduelhamit/how-huh/issues/13): `go test -tags eval ./...` reuses seam 1 with **real** Backends, built per Route and bypassing selection. It feeds each case's Context into the real core, so the shipped prompts and the user-message builder are what's tested.
  - **Cases**: the 22 prototype cases move to `eval/cases.jsonl`, with fields `id`, `cmd`, the Context (`os`, `shell`, `locale`, `tools`), then `text` or `exchange`.
    - How cases carry `must_match` / `must_not_match` regex lists, or `"empty": true`.
    - Huh cases carry a `rubric`.
    - The set grows only by regression.
  - **Runs**: each case runs 3 times on each Route. On the Claude Code Route, `claude` authenticates with the same `ANTHROPIC_API_KEY`, and `SHELL` is set to the case's shell.
  - **Grading**: How is judged by its regexes. Huh is judged by a grader: an API Route Backend with a pinned full Sonnet ID, effort low and its own prompt, returning `{pass, hard_failures[], drift[]}`.
    - Hard failures fail the run: a wrong or made-up fact, the wrong language, wrong shell semantics, a refusal, a heading, a missing summary sentence or bullets.
    - Drift is only reported.
  - **Pass**: a case passes when all 3 runs pass on both Routes, and the check passes when every case does.
  - **Workflow**: `workflow_dispatch` only, on `ubuntu-latest` and `macos-latest`, with each case on the runner that matches its Context OS. It uses the `ANTHROPIC_API_KEY` repo secret and the latest Claude Code. The job summary lists failures and drift.
  - **When it's required**: before `v1.0.0`, then before any release that changes a prompt, the Context format, the model ID or Claude Code compatibility. The README's maintainer checklist enforces this.
  - The prototype's `run.sh` is retired.
- **Booby-trapped-folder check** (ADR 0001): a test on the real Claude Code Route runs from a folder with project hooks, an `.mcp.json` server, a `CLAUDE.md` and a `.claude/settings.json` `env` that redirects `ANTHROPIC_BASE_URL`. It asserts that none of them takes effect. It needs a real Claude Code, so it lives in the eval suite and runs whenever the eval does.
- **Prior art**: there are no tests in the repo yet. The throwaway branches show the shapes: `prototype/system-prompts` (`cases.jsonl` and the user-message builder in `run.sh`) and `prototype/how-after-answer` (the menu and the wrapper code).

## Out of Scope

- Windows and PowerShell.
- A second Backend: the boundary is designed for one, not proven with one.
- The Go SDK's cloud-provider packages (Bedrock, Vertex, Foundry, Claude Platform on AWS/GCP). Cloud-only users go through the Claude Code Route.
- A target type (`-t shell|gh|git`) and compatibility with `gh copilot` flags.
- Rating, feedback and telemetry.
- A `gh` extension form (`gh how`).
- `.deb`/`.rpm`, AUR, Nix and Homebrew core. If the AUR comes later, it uses `how-huh` with `conflicts=('how' 'how-cli' 'how-cli-bin')`.
- Streaming output, a verbosity switch, a config file, `--model`, `--debug`, localized error messages, a user-extensible probe list, and a Context off switch.
- A wrapper for bash < 4.4.

## Further Notes

- **Name collisions** ([Do the names how and huh collide with existing tools?](https://github.com/abduelhamit/how-huh/issues/8)): none in Homebrew core, Debian/Ubuntu, Arch official, Nixpkgs or shell builtins. Expect discoverability competition from small same-niche AI CLIs.
- **Accepted gaps**:
  - A gateway that rejects `output_config.format` breaks How on the API Route; this isn't detected.
  - `how 2>/dev/null` hides the input prompt and waits.
- **Unverified facts** carried over from the tickets:
  - Claude Code's exact `-p` output on a refusal and on `error_max_structured_output_retries`.
  - The API's message text for an unknown model.
  - The Go SDK's dead-port error text.
  - The exact lipgloss/glamour API for detecting a dark or light background, which [How does Huh present its explanation?](https://github.com/abduelhamit/how-huh/issues/5) left to be checked. The decided behavior is auto-detection with a `GLAMOUR_STYLE` override, on whichever stream Huh renders to.
- **Minor choices the tickets left to the builder**. None of them changes the CLI surface, so the builder picks one and documents it in code:
  - the `max_tokens` value per call
  - the clipboard mechanism behind Copy, and its error when no clipboard tool exists (the prototype used `pbcopy`); like other menu errors, it returns to the menu
  - whether Copy and Run it end How or return to the menu (the prototype ended it), and How's exit code after Run it
  - the `installed tools:` line when no probed tool is found
- **Upstream ask**: anthropic-sdk-go should export `NoCredentialsError`, which would retire the error-text shortcut in Route selection.
