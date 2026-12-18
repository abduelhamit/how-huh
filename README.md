# how-huh

**How** turns a plain-language task into a shell command, and **Huh** explains a shell command in plain language, using Claude.

```sh
how "find files over 100 MB"
how            # type the task at the prompt, no quoting needed
huh 'find . -name "*.log" | xargs rm'
pbpaste | huh
huh            # paste the command at the prompt, no quoting needed
```

## Install

With Homebrew, on macOS or Linux:

```sh
brew install abduelhamit/tap/how-huh
```

Or download `how-huh_<version>_<os>_<arch>.tar.gz` for your system from [Releases](https://github.com/abduelhamit/how-huh/releases). Each archive holds both commands. Verify it with the [GitHub CLI](https://cli.github.com), then put `how` and `huh` on your `PATH`:

```sh
gh attestation verify how-huh_0.2.0_linux_amd64.tar.gz --repo abduelhamit/how-huh
tar -xzf how-huh_0.2.0_linux_amd64.tar.gz how huh
```

Or build from source with Go:

```sh
go install github.com/abduelhamit/how-huh/cmd/how@latest
go install github.com/abduelhamit/how-huh/cmd/huh@latest
```

## Setup

How and Huh need no configuration of their own and never ask for, store or read a credential. They reach Claude through the first of these that works:

1. **An Anthropic API credential**, through the Anthropic API with whatever the [Anthropic Go SDK](https://github.com/anthropics/anthropic-sdk-go) finds: `ANTHROPIC_API_KEY` with a key from [console.anthropic.com](https://console.anthropic.com), or an LLM gateway (`ANTHROPIC_BASE_URL` set to the gateway, `ANTHROPIC_AUTH_TOKEN` to its token).
2. **A login from `ant auth login`**, the profile named in `ANTHROPIC_PROFILE`, or workload identity federation, also through the Anthropic API.
3. **Your installed, logged-in Claude Code**, version 2.1.314 or later, when no API credential is found and `claude` is on your `PATH`. This also covers Claude Code set up for Amazon Bedrock, Google Vertex AI or Microsoft Foundry.

An API credential wins; Claude Code is used only when none is found.

How and Huh use Claude Haiku. If your account or gateway only allows certain models, set `HOWHUH_MODEL` to one of them; it is passed as is to the Anthropic API or to Claude Code. They run it at high effort; set `HOWHUH_EFFORT` to `low`, `medium`, `xhigh` or `max` to trade accuracy for speed and cost, or the other way.

## How's menu

On a terminal, How shows its command and asks what to do with it:

- **Run it** runs the command in a child `$SHELL` and ends with its exit code. A `cd` or `export` there doesn't reach your shell; the [Shell wrapper](#shell-wrapper) fixes that.
- **Copy to clipboard** copies the command (with `pbcopy`, `wl-copy`, `xclip` or `xsel`).
- **Revise** asks what should change and answers again, keeping every earlier refinement.
- **Explain (Huh)** shows Huh's explanation of the command, then the menu again.
- **Cancel**, Esc or Ctrl-C runs nothing and exits with 130.

When its output is piped or captured (`how … | pbcopy`), How prints just the command.

## Shell wrapper

With the Shell wrapper, How's menu offers **Put on prompt** in place of **Run it**: the command lands on your prompt, to edit and run there, so `cd` and `export` take effect in your shell. Pipes and exit codes work as without it, and in zsh, `?` and `*` in a task need no quoting.

The first time you run How on a terminal in zsh, bash 4.4 or later, or fish, it offers once, before anything else, to add the line below for you, and says what it wrote. Whatever you answer, it doesn't ask again; it remembers that in `${XDG_STATE_HOME:-~/.local/state}/how-huh/`.

Or add the line for your shell; it makes `how` load the wrapper code at shell start, so it stays current when you upgrade:

| Shell | File | Line |
|---|---|---|
| zsh | `${ZDOTDIR:-$HOME}/.zshrc` | `command -v how >/dev/null && eval "$(how --shell-init zsh)"  # how-huh shell wrapper` |
| bash 4.4 or later | `~/.bashrc` | `command -v how >/dev/null && eval "$(how --shell-init bash)"  # how-huh shell wrapper` |
| fish | `${XDG_CONFIG_HOME:-~/.config}/fish/conf.d/how-huh.fish` | `command -q how; and how --shell-init fish \| source` |

Then open a new shell. To remove the wrapper, delete that line (for fish, the file).

- **bash** can't fill its own prompt from a function, so the wrapper shows your prompt with the command on a line to edit. Enter runs it in your shell and puts it in your history; Ctrl-C runs nothing. `declare` and `local` in the command stay local to the wrapper. bash before 4.4, such as macOS's `/bin/bash` 3.2, gets no wrapper, and How offers **Run it** there; install a newer bash (`brew install bash`) for **Put on prompt**.
- **fish** 3.4.0 has a bug that keeps the command off the prompt; it's fixed in 3.4.1.

## Quoting

Your shell reads a task or command before How or Huh do:

- An apostrophe (`what's my ip`) starts a quote in every shell.
- zsh fails on `?` and `*` with `no matches found`, unless the Shell wrapper is set up.
- bash silently swaps in a matching file name for `?` or `*`.
- fish fails on an unmatched `*`, and before fish 4.0 on `?` too.

To avoid all of these, quote the input (`how "what's my ip?"`), or run `how` or `huh` bare and type it at the prompt. Pipe multi-line commands into Huh (`pbpaste | huh`).

## What How and Huh send

Besides your task or command, How and Huh send this Context:

- `os`: your OS and its version; on Linux, the distribution and its version.
- `shell`: the name of your shell: the Shell wrapper's when How runs through it, else from `$SHELL`.
- `answer language`: the language of your locale (`LC_ALL`, `LC_MESSAGES` or `LANG`), or `en`.
- `installed tools` (How only): which tools from a fixed list, such as `rg`, `fd` and `jq`, are on your `PATH`.

They never send your working directory, shell history, file listings, git state or the date.

Through Claude Code, Claude Code itself also sends your account email, your working directory and whether it's a git repository, your OS version, `$SHELL` and today's date. How and Huh can't turn that off. They do keep the folder's own setup out: Claude Code runs without its hooks, MCP servers, `CLAUDE.md` and project settings, and without tools.

## Troubleshooting

**The model isn't found, or isn't allowed.** How and Huh use Claude Haiku (`claude-haiku-5-5`). If your account or gateway doesn't offer it, set `HOWHUH_MODEL` to a model it does; the value is passed as is. If you already set it and get a "not found" error, unset it or pick another model your credential can use.

**How fails through a gateway, but Huh works.** How asks the Anthropic API for structured output, a JSON answer, and Huh doesn't. A gateway that rejects structured outputs breaks How only; the error shows the gateway's own message.

**How and Huh use the Anthropic API, but you want Claude Code.** An API credential always wins. Unset `ANTHROPIC_API_KEY` (and `ANTHROPIC_AUTH_TOKEN`), or log out of `ant`, and How and Huh use your installed, logged-in Claude Code.

## Releasing (maintainer checklist)

One-time setup, before the first release:

1. Create the public repo `abduelhamit/homebrew-tap`, initialized with a README so it has a default branch.
2. Create a fine-grained personal access token with access to only `abduelhamit/homebrew-tap` and **Contents: Read and write**.
3. Add it to this repo as the Actions secret `HOMEBREW_TAP_TOKEN`. Renew it before it expires; the tap job fails without it.

Cut a release when one of these happens:

- a user-visible fix or feature
- a model ID change
- a Claude Code compatibility change
- a vulnerability that How or Huh can reach (Dependabot and `govulncheck` in CI report them)

For each release:

1. Before `v1.0.0`, and before any release that changes a prompt, the Context format, the model ID or Claude Code compatibility, dispatch the eval workflow and make it pass.
2. Tag `main` and push the tag:

   ```sh
   git switch main && git pull
   git tag vX.Y.Z && git push origin vX.Y.Z
   ```

3. The Release workflow publishes the GitHub Release with the archives, `checksums.txt`, their attestation and a changelog, then commits the new formula to the tap. Check that both jobs passed.
