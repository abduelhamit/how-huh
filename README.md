# how-huh

**Huh** explains a shell command in plain language, using Claude.

```sh
huh 'find . -name "*.log" | xargs rm'
pbpaste | huh
huh            # paste the command at the prompt, no quoting needed
```

## Install

```sh
go install github.com/abduelhamit/how-huh/cmd/huh@latest
```

## Setup

Huh needs no configuration of its own and never asks for, stores or reads a credential. It uses the Anthropic API with whatever credential the [Anthropic Go SDK](https://github.com/anthropics/anthropic-sdk-go) finds:

- `ANTHROPIC_API_KEY`, with a key from [console.anthropic.com](https://console.anthropic.com).
- A login from `ant auth login`, or the profile named in `ANTHROPIC_PROFILE`.
- An LLM gateway: set `ANTHROPIC_BASE_URL` to the gateway and `ANTHROPIC_AUTH_TOKEN` to its token.

Huh uses Claude Haiku. If your account or gateway only allows certain models, set `HOWHUH_MODEL` to one of them.
