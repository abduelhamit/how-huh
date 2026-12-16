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

How and Huh use Claude Haiku. If your account or gateway only allows certain models, set `HOWHUH_MODEL` to one of them; it is passed as is to the Anthropic API or to Claude Code.

## What How and Huh send

Besides your task or command, How and Huh send this Context:

- `os`: your OS and its version; on Linux, the distribution and its version.
- `shell`: the name of your shell, from `$SHELL`.
- `answer language`: the language of your locale (`LC_ALL`, `LC_MESSAGES` or `LANG`), or `en`.
- `installed tools` (How only): which tools from a fixed list, such as `rg`, `fd` and `jq`, are on your `PATH`.

They never send your working directory, shell history, file listings, git state or the date.

Through Claude Code, Claude Code itself also sends your account email, your working directory and whether it's a git repository, your OS version, `$SHELL` and today's date. How and Huh can't turn that off. They do keep the folder's own setup out: Claude Code runs without its hooks, MCP servers, `CLAUDE.md` and project settings, and without tools.

## Troubleshooting

**The model isn't found, or isn't allowed.** How and Huh use Claude Haiku (`claude-haiku-5-5`). If your account or gateway doesn't offer it, set `HOWHUH_MODEL` to a model it does; the value is passed as is. If you already set it and get a "not found" error, unset it or pick another model your credential can use.

**How fails through a gateway, but Huh works.** How asks the Anthropic API for structured output, a JSON answer, and Huh doesn't. A gateway that rejects structured outputs breaks How only; the error shows the gateway's own message.

**How and Huh use the Anthropic API, but you want Claude Code.** An API credential always wins. Unset `ANTHROPIC_API_KEY` (and `ANTHROPIC_AUTH_TOKEN`), or log out of `ant`, and How and Huh use your installed, logged-in Claude Code.
