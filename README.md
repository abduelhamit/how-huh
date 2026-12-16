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

How and Huh need no configuration of their own and never ask for, store or read a credential. They use the Anthropic API with whatever credential the [Anthropic Go SDK](https://github.com/anthropics/anthropic-sdk-go) finds:

- `ANTHROPIC_API_KEY`, with a key from [console.anthropic.com](https://console.anthropic.com).
- A login from `ant auth login`, or the profile named in `ANTHROPIC_PROFILE`.
- An LLM gateway: set `ANTHROPIC_BASE_URL` to the gateway and `ANTHROPIC_AUTH_TOKEN` to its token.

How and Huh use Claude Haiku. If your account or gateway only allows certain models, set `HOWHUH_MODEL` to one of them.

## Troubleshooting

**The model isn't found, or isn't allowed.** How and Huh use Claude Haiku (`claude-haiku-5-5`). If your account or gateway doesn't offer it, set `HOWHUH_MODEL` to a model it does; the value is passed as is. If you already set it and get a "not found" error, unset it or pick another model your credential can use.

**How fails through a gateway, but Huh works.** How asks the Anthropic API for structured output, a JSON answer, and Huh doesn't. A gateway that rejects structured outputs breaks How only; the error shows the gateway's own message.
