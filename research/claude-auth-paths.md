# Which ways may a third-party CLI authenticate to Claude?

Research for [#2](https://github.com/abduelhamit/how-huh/issues/2). Sources read on 2026-12-16. Go SDK checked at
`github.com/anthropics/anthropic-sdk-go/v2` v2.23.0 (commit `ee4932ab7`).

Every claim is tagged **[verified]** (quoted or read from the cited primary source) or **[inference]** (my reading,
not stated by a source).

## Answer

| Path | Permitted for an OSS third-party CLI? | User needs | Cost to user | Go SDK |
| --- | --- | --- | --- | --- |
| Anthropic API key (`ANTHROPIC_API_KEY`) | Yes, the documented developer path | Claude Console account, prepaid credits, API key | Pay per token; no free tier, $5 minimum credit purchase. Max/Ultra/Team plans include $100–$500/month API credits | Yes, default (`anthropic.NewClient()`) |
| `ant auth login` profile (Console OAuth, keyless) | Yes [inference: it is a Console credential, not a Claude.ai one] | `ant` CLI, Console account, `ant auth login` | Same as API key, billed to the Console org | Yes, default credential chain reads profiles |
| Workload Identity Federation | Yes, but for CI/servers, not end-user laptops | Console org admin sets up a federation rule | Same as API key | Yes, default credential chain |
| Amazon Bedrock (`bedrock-mantle` / `bedrock-runtime`) | Yes ("supported cloud provider") | AWS account, model access, IAM creds or Bedrock API key | AWS bills at AWS prices; regional endpoints +10% | Yes, `bedrock` package |
| Claude Platform on AWS | Yes | AWS account, Marketplace sign-up, workspace ID | AWS Marketplace, Anthropic list prices in CCUs | Yes, `aws` package (beta) |
| Google Vertex AI / Agent Platform (Google managed) | Yes | GCP project, Claude enabled, ADC (`gcloud auth application-default login`) | Google Cloud bills at Google prices; multi-region/regional +10% | Yes, `vertex` package |
| Claude Models on Google Cloud (Anthropic managed) | Yes | GCP project, Marketplace sign-up, workspace ID, ADC | Google Cloud Marketplace, CCUs | Yes, `googlecloud` package (beta) |
| Microsoft Foundry | Yes | Azure resource with a Claude deployment, key or Entra ID | Azure Marketplace, CCUs | Yes, `foundry` package |
| LLM gateway / proxy (`ANTHROPIC_BASE_URL` + `ANTHROPIC_AUTH_TOKEN`) | Yes, if the gateway's own auth is a permitted one [inference] | A gateway the user's org runs | Whatever the gateway bills | Yes, default (env vars honored) |
| Delegate to installed Claude Code (`claude -p`), user signed in with API key or cloud creds | Yes | Claude Code installed and configured | Per token, as above | Not applicable: subprocess, no Go Agent SDK |
| Delegate to installed Claude Code (`claude -p`), user signed in with Pro/Max subscription | **Gray area.** Not explicitly forbidden if the tool never touches credentials; Anthropic forbids third parties "offering" Claude.ai login or rate limits | Claude Code installed, user ran `/login` | Counts against plan limits | Not applicable |
| Reuse a Pro/Max subscription OAuth token directly (read Claude Code's keychain, `CLAUDE_CODE_OAUTH_TOKEN`, own OAuth flow) | **No. Explicitly forbidden** | — | — | No support, and must not be added |

**Recommendation for v1 [inference]:** the Claude Backend should use the Go SDK's default credential chain
(`anthropic.NewClient()` with no credential option), which covers API key, `ANTHROPIC_AUTH_TOKEN` gateways,
`ant auth login` profiles, and WIF for free, plus opt-in Bedrock and Vertex. Do not implement any subscription
login. Treat `claude -p` delegation as an open decision; if adopted, it must never read, store, or pass
subscription credentials.

## Terms that govern every path

### Subscription (Claude.ai) credentials are for Anthropic's own apps

[verified] From [Claude Code: Legal and compliance, "Authentication and credential use"](https://code.claude.com/docs/en/legal-and-compliance):

> **OAuth authentication** is intended exclusively for purchasers of Claude Free, Pro, Max, Ultra, Team, and
> Enterprise subscription plans and is designed to support ordinary use of Claude Code and other native Anthropic
> applications.

> **Developers** building products or services that interact with Claude's capabilities, including those using the
> Agent SDK, should use API key authentication through Claude Console or a supported cloud provider. Anthropic does
> not permit third-party developers to offer Claude.ai login into their own applications, or to route requests
> through Free, Pro, Max, or Ultra plan credentials on behalf of their users. Moreover, developers may not collect,
> store, or intermediate Claude.ai credentials or session tokens — sign-in to a Claude account must complete through
> Anthropic's own flow.

> [...] Nor does it prevent an end user from signing in to the unmodified Claude Code binary with their own Claude
> subscription [...]

> Anthropic reserves the right to take measures to enforce these restrictions and may do so without prior notice.

[verified] From [Agent SDK overview](https://code.claude.com/docs/en/agent-sdk/overview):

> Unless previously approved, Anthropic does not allow third party developers to offer claude.ai login or rate limits
> for their products, including agents built on the Claude Agent SDK. Use the API key authentication methods
> described in the Quickstart instead.

### Consumer Terms bar scripted access except by API key

[verified] [Consumer Terms of Service](https://www.anthropic.com/legal/consumer-terms) (effective Oct 8, 2025), which
govern Free, Pro, Max, and Ultra users per the legal page above. Section 3 prohibits, "Except when you are accessing
our Services via an Anthropic API Key or where we otherwise explicitly permit it", accessing the Services "through
automated or non-human means, whether through a bot, script, or otherwise". Section 2: "You may not share your
Account login information, Anthropic API key, or Account credentials with anyone else".

[inference] Claude Code's own `-p` mode is an "explicitly permit[ted]" automated use (it is documented by Anthropic
and the legal page says Pro/Max limits "assume ordinary, individual usage of Claude Code and the Agent SDK"). A
third-party tool calling the API with a subscription token is not.

## Path details

### 1. Anthropic API key

- **Permitted** [verified]: the legal page above names "API key authentication through Claude Console" as the path
  for developers.
- **User needs** [verified]: a Claude Console account and a Developer API key
  ([Authentication](https://platform.claude.com/docs/en/manage-claude/authentication)).
- **Cost** [verified]: per million tokens, e.g. Claude Opus 5.5 $4 in / $20 out, Sonnet 5.5 $2 / $10, Haiku 5.5
  $0.10 / $0.50 for prompts up to 100k tokens ([Pricing](https://platform.claude.com/docs/en/about-claude/pricing)).
  "The Claude API has no free tier or self-serve trial, and new accounts don't include free credits"; minimum credit
  purchase $5. Max ($100), Ultra ($200), and Team (up to $500 pooled) plans include monthly API credits once the
  subscriber links a Console organization; Free, Pro, and Enterprise don't
  ([API credits for Max, Ultra, and Team plans](https://platform.claude.com/docs/en/about-claude/api-credits-for-subscribers)).
- **Go SDK** [verified]: `anthropic.NewClient()` reads `ANTHROPIC_API_KEY`; `option.WithAPIKey` overrides
  (`client.go`, [Go SDK docs](https://platform.claude.com/docs/en/cli-sdks-libraries/sdks/go)).

[inference] The API credits are the legitimate answer to "I already pay for Max, can I use how/huh with it?": yes,
through an API key or `ant auth login` in the linked Console organization, not through the subscription login.

### 2. `ant auth login` profile and Workload Identity Federation

- **What it is** [verified]: "`ant auth login` lets you call the API without creating or managing an API key. It
  opens a browser-based OAuth flow against the Claude Console" and stores a workspace-scoped token under the
  Anthropic config directory (`~/.config/anthropic` by default)
  ([CLI authentication options](https://platform.claude.com/docs/en/cli-sdks-libraries/cli/authentication)). It is
  "intended for local development and scripting on your own machine"; WIF is for CI, servers, and containers.
- **Permitted** [inference]: this is a Console (API) credential billed to the user's Console organization, not a
  Claude.ai subscription credential, so the subscription restriction does not apply. Anthropic's own SDKs pick it up
  automatically: "A client created with no arguments uses it"
  ([Authentication](https://platform.claude.com/docs/en/manage-claude/authentication)).
- **Cost** [verified]: billed like an API key, to the profile's organization (Claude Code docs: "requests can use
  that credential instead, billed to its organization",
  [Authentication](https://code.claude.com/docs/en/authentication)).
- **Go SDK** [verified]: `DefaultClientOptions` walks `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`,
  `ANTHROPIC_PROFILE`, federation env vars, then the active/`default` profile; `config.AuthenticationTypeUserOAuth`
  is documented as "minted through a user-interactive OAuth flow (e.g. `ant auth login`)" (`client.go`,
  `config/config.go`).

### 3. Amazon Bedrock

- **Permitted** [verified]: "a supported cloud provider" (legal page). Bedrock is AWS-operated.
- **User needs** [verified]: "An AWS account with Amazon Bedrock model access enabled for the Claude models you
  intend to use", plus IAM credentials (SigV4) or an Amazon Bedrock API key via `AWS_BEARER_TOKEN_BEDROCK`
  ([Claude in Amazon Bedrock](https://platform.claude.com/docs/en/build-with-claude/claude-in-amazon-bedrock)).
  Two endpoints: `bedrock-mantle` (Messages API shape) and `bedrock-runtime` (`InvokeModel`/`Converse`).
- **Cost** [verified]: AWS bills ("partner-operated cloud platforms, where the cloud provider invoices you"); see
  [Amazon Bedrock pricing](https://aws.amazon.com/bedrock/pricing/). Regional endpoints carry a 10% premium over
  global. API credits from subscriptions don't apply to any cloud platform.
- **Go SDK** [verified]: `bedrock.NewMantleClient` for `bedrock-mantle`; `bedrock.WithLoadDefaultConfig(ctx)` /
  `bedrock.WithConfig(cfg)` for `bedrock-runtime`. Auth order in `bedrock.WithConfig`: `AWS_BEARER_TOKEN_BEDROCK`,
  then bearer provider or SigV4 credentials (`bedrock/bedrock.go`).
- **Limits** [verified]: `bedrock-mantle` lacks the Models API, Message Batches, server-side tools, and Files API.
  Model IDs carry an `anthropic.` prefix.

### 4. Claude Platform on AWS

- **What it is** [verified]: "Unlike Amazon Bedrock, where AWS operates the inference stack, Anthropic operates
  Claude Platform on AWS. AWS provides the authentication layer (SigV4 or API key), IAM-based access control, and
  billing integration through AWS Marketplace"
  ([Claude Platform on AWS](https://platform.claude.com/docs/en/build-with-claude/claude-platform-on-aws)).
- **User needs** [verified]: sign-up in the AWS Console (provisions a new Anthropic organization), a workspace ID
  (`ANTHROPIC_AWS_WORKSPACE_ID`), IAM permission `aws-external-anthropic:CreateInference`; SigV4 or
  `ANTHROPIC_AWS_API_KEY`.
- **Cost** [verified]: AWS Marketplace in Claude Consumption Units at $0.01 each, rated at Anthropic list prices
  ([Pricing](https://platform.claude.com/docs/en/about-claude/pricing#claude-platform-on-aws-pricing)).
- **Go SDK** [verified]: `anthropicaws.NewClient(ctx, cfg)` from `.../v2/aws`, "Available in beta".

### 5. Google Vertex AI (Claude Models on Google Cloud, Google managed)

Google now calls Vertex AI "Agent Platform"; the SDK package is still `vertex`.

- **Permitted** [verified]: supported cloud provider.
- **User needs** [verified]: "A Google Cloud project that can use Agent Platform", an IAM role with
  `aiplatform.endpoints.predict` (e.g. `roles/aiplatform.user`), and Application Default Credentials, e.g.
  `gcloud auth application-default login`
  ([Google managed](https://platform.claude.com/docs/en/build-with-claude/claude-models-on-google-cloud/google-managed)).
- **Cost** [verified]: "Google Cloud invoices you"; multi-region and regional endpoints cost 10% more than global.
- **Go SDK** [verified]: `anthropic.NewClient(vertex.WithGoogleAuth(ctx, region, projectID))` or
  `vertex.WithCredentials(...)`.
- **Limits** [verified]: no Models API, Message Batches, Files API, code execution, or web fetch.

### 6. Claude Models on Google Cloud (Anthropic managed)

- **What it is** [verified]: Anthropic operates the Claude API at `claude.googleapis.com`; billed through Google Cloud
  Marketplace; Google Cloud credentials (ADC); a new Anthropic organization is created for the project
  ([overview](https://platform.claude.com/docs/en/build-with-claude/claude-models-on-google-cloud/overview)).
- **Go SDK** [verified]: `googlecloud.NewClient(ctx, cfg)`, "This client is in beta"; workspace via
  `ANTHROPIC_GOOGLE_CLOUD_WORKSPACE_ID`.

### 7. Microsoft Foundry

- **Permitted** [verified]: listed among "3P inference provider credential (Amazon Bedrock, Google Cloud's Agent
  Platform, Microsoft Foundry)" on the legal page.
- **Cost** [verified]: Azure Marketplace, CCUs at Anthropic list prices.
- **Go SDK** [verified]: `foundry.NewClient(cfg)`; `ANTHROPIC_FOUNDRY_API_KEY` + `ANTHROPIC_FOUNDRY_RESOURCE`, or an
  Entra ID token provider. "Foundry does not serve the Models API [...] or Message Batches" (`foundry/foundry.go`).

### 8. LLM gateway or proxy

- [verified] The Go SDK honors `ANTHROPIC_BASE_URL` and `ANTHROPIC_AUTH_TOKEN` (sent as `Authorization: Bearer`) by
  default (`client.go`). Claude Code documents the same pair for "an LLM gateway or proxy that authenticates with
  bearer tokens" ([Authentication](https://code.claude.com/docs/en/authentication)).
- [inference] Permitted as long as the gateway itself authenticates upstream with an API key or cloud credentials.
  Comes free with the default client; nothing to build.

### 9. Delegate to an installed Claude Code (`claude -p`)

- **Officially supported mechanism** [verified]: "To drive the same agent loop from a language other than Python or
  TypeScript, run the CLI as a subprocess with the `-p` flag and `--output-format json`"
  ([Agent SDK overview](https://code.claude.com/docs/en/agent-sdk/overview)). The Agent SDK itself exists for Python
  and TypeScript only; there is no Go Agent SDK.
- **With an API key or cloud credentials**: permitted [inference: same billing and terms as paths 1–7, Claude Code
  merely spends the user's own credential].
- **With the user's Pro/Max subscription**: **gray area**.
  - For [verified]: "Nor does it prevent an end user from signing in to the unmodified Claude Code binary with their
    own Claude subscription"; Pro/Max limits "assume ordinary, individual usage of Claude Code and the Agent SDK".
    The section "Can customers offer Claude Code in their products?" allows "running Claude Code in your products"
    under the Commercial Terms if the binary is unmodified, no auth method is disabled, and "Each end user must
    authenticate with their own Anthropic API key, Claude subscription plan credentials, or 3P inference provider
    credential".
  - Against [verified]: third parties may not "offer claude.ai login or rate limits for their products" or "route
    requests through Free, Pro, Max, or Ultra plan credentials on behalf of their users".
  - [inference] A local OSS CLI that shells out to the user's own, self-installed, self-logged-in `claude` and never
    reads or passes credentials plausibly falls on the permitted side. Marketing it as "use your Claude subscription"
    plausibly does not. Anthropic invites "contact sales" for questions about permitted methods; that is the only
    way to get certainty.
- **Cost** [verified]: subscription usage counts against plan limits; with `--output-format json` the result
  includes a client-side `total_cost_usd` estimate ([Headless](https://code.claude.com/docs/en/headless)).
- **Technical catch** [verified]: `--bare` (recommended for scripted calls, and slated to become the `-p` default)
  "doesn't use your claude.ai login, your Console login, or the `CLAUDE_CODE_OAUTH_TOKEN` variable". So subscription
  delegation needs non-bare mode, where "`claude -p` runs the hooks in a project's `.claude/settings.json` and
  connects the MCP servers in its `.mcp.json`, even in a folder you've never trusted"
  ([Headless](https://code.claude.com/docs/en/headless)). `huh` runs in arbitrary directories, so this is a real
  risk. [inference] It is also a full agent loop with tools, which is heavier than one Messages call.

### 10. Reuse a Pro/Max subscription OAuth token directly

- **Forbidden** [verified]: see "Terms that govern every path". This covers reading Claude Code's stored credentials
  (macOS Keychain or `~/.claude/.credentials.json`), asking the user for a `claude setup-token` /
  `CLAUDE_CODE_OAUTH_TOKEN`, or running our own Claude.ai OAuth flow. `claude setup-token` exists for "CI pipelines,
  scripts" that run Claude Code itself ([Authentication](https://code.claude.com/docs/en/authentication)), not for
  other tools.
- **Go SDK** [verified]: no support. The default chain has no Claude.ai/`CLAUDE_CODE_OAUTH_TOKEN` source; grep of
  the SDK for `CLAUDE_CODE_OAUTH_TOKEN` finds nothing.

## Not checked

- The Commercial Terms' full text (only the Claude Code legal page's summary of them).
- Microsoft Foundry's own setup page and Bedrock's `bedrock-runtime` page (relied on the Go SDK and pricing pages).
- Whether `claude -p` flags such as `--setting-sources` or `--strict-mcp-config` can neutralize untrusted project
  hooks and MCP servers in non-bare mode.
