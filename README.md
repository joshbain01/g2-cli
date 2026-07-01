# G2 CLI

**Turn G2's official review and ratings API into instant competitive battlecards, switching-flow graphs, and category market maps — not just endpoint mirrors.**

G2's Data API gives you products, ratings, segmented reviews, and switching data — but only one product idea's worth of research at a time via the web UI. This CLI mirrors it locally so you can join across products, categories, and syncs to answer the marketing-research question that actually matters: does the market data support or challenge my new product idea against a named incumbent.

## Install

The recommended path installs both the `g2-pp-cli` binary and the `pp-g2` agent skill (Claude Code, Codex, Cursor, Gemini CLI, GitHub Copilot, and other agents supported by the upstream [`skills`](https://github.com/vercel-labs/skills) CLI) in one shot:

```bash
npx -y @mvanhorn/printing-press-library install g2
```

For CLI only (no skill):

```bash
npx -y @mvanhorn/printing-press-library install g2 --cli-only
```

For skill only — installs the skill into the same agents as the default command above, but skips the CLI binary (use this to update or reinstall just the skill):

```bash
npx -y @mvanhorn/printing-press-library install g2 --skill-only
```

To constrain the skill install to one or more specific agents (repeatable — agent names match the [`skills`](https://github.com/vercel-labs/skills) CLI):

```bash
npx -y @mvanhorn/printing-press-library install g2 --agent claude-code
npx -y @mvanhorn/printing-press-library install g2 --agent claude-code --agent codex
```

### Without Node (Go fallback)

If `npx` isn't available (no Node, offline), install the CLI directly via Go (requires Go 1.26.4 or newer):

```bash
go install github.com/mvanhorn/printing-press-library/library/marketing/g2/cmd/g2-pp-cli@latest
```

This installs the CLI only — no skill.

### Pre-built binary

Download a pre-built binary for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/g2-current). On macOS, clear the Gatekeeper quarantine: `xattr -d com.apple.quarantine <binary>`. On Unix, mark it executable: `chmod +x <binary>`.

<!-- pp-hermes-install-anchor -->
## Install for Hermes

Install the CLI binary first. The installer writes binaries to a per-user managed bin directory by default: `$HOME/.local/bin` on macOS/Linux and `%LOCALAPPDATA%\Programs\PrintingPress\bin` on Windows.

```bash
npx -y @mvanhorn/printing-press-library install g2 --cli-only
```

Then install the focused Hermes skill.

From the Hermes CLI:

```bash
hermes skills install mvanhorn/printing-press-library/cli-skills/pp-g2 --force
```

Inside a Hermes chat session:

```bash
/skills install mvanhorn/printing-press-library/cli-skills/pp-g2 --force
```

Restart the Hermes session or gateway if the newly installed skill is not visible immediately.

## Install for OpenClaw
Install both the CLI binary and the focused OpenClaw skill. The installer defaults binaries to a per-user bin directory (`$HOME/.local/bin` on macOS/Linux, `%LOCALAPPDATA%\Programs\PrintingPress\bin` on Windows):

```bash
npx -y @mvanhorn/printing-press-library install g2 --agent openclaw
```

Restart the OpenClaw session or gateway if the newly installed skill is not visible immediately.

## Use with Claude Desktop

This CLI ships an [MCPB](https://github.com/modelcontextprotocol/mcpb) bundle — Claude Desktop's standard format for one-click MCP extension installs (no JSON config required).

To install:

1. Download the `.mcpb` for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/g2-current).
2. Double-click the `.mcpb` file. Claude Desktop opens and walks you through the install.
3. Fill in `G2_API_TOKEN` when Claude Desktop prompts you.

Requires Claude Desktop 1.0.0 or later. Pre-built bundles ship for macOS Apple Silicon (`darwin-arm64`) and Windows (`amd64`, `arm64`); for other platforms, use the manual config below.

<details>
<summary>Manual JSON config (advanced)</summary>

If you can't use the MCPB bundle (older Claude Desktop, unsupported platform), install the MCP binary and configure it manually.


```bash
go install github.com/mvanhorn/printing-press-library/library/marketing/g2/cmd/g2-pp-mcp@latest
```

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "g2": {
      "command": "g2-pp-mcp",
      "env": {
        "G2_DEFAULT_HOST": "<defaultHost>",
        "G2_SUBJECT_PRODUCT_ID": "<subject_product_id>",
        "G2_API_TOKEN": "<your-key>"
      }
    }
  }
}
```

</details>

## Authentication

G2's Developer Portal presents a self-serve 'create token' flow, but real access to product/review/Buyer Intent data requires an active G2 commercial subscription (e.g. G2 Marketing Solutions) — it is not a free anonymous-signup API. Set `G2_API_TOKEN` to your Bearer token once you have one from your G2 account team or the Developer Portal. Some resources (Grid reports, Buyer Intent/Market Signals, the beta Data Solutions endpoint) require additional entitlements beyond a base token and will return an honest 403 if your plan doesn't include them.

## Quick Start

```bash
# Verify the binary and config resolve before touching the network.
g2-pp-cli doctor --dry-run

# Find G2 product IDs/slugs in a category to use in later commands.
g2-pp-cli products get --filter-query "observability" --json

# The flagship workflow: one command, full competitive comparison.
g2-pp-cli battlecard my-observability-platform solarwinds-observability-cloud --json

# Sync the local store before running category-wide or historical-trend commands.
g2-pp-cli sync --resources products,reviews --json

# Map the competitive landscape of an entire category.
g2-pp-cli categories market-map it-infrastructure-monitoring --json

```

## Unique Features

These capabilities aren't available in any other tool for this API.

### Competitive intelligence
- **`battlecard`** — Generate a one-shot competitive battlecard for your product idea against a named incumbent: ratings, segment breakdown, switching flow, and review-count maturity in one table.

  _Reach for this first when validating a new product idea against a named incumbent — it's the single command that answers 'does the market data support or challenge this positioning'._

  ```bash
  g2-pp-cli battlecard my-observability-platform solarwinds-observability-cloud --json
  ```
- **`categories switching-matrix`** — Build a category-wide graph of which vendors are losing customers to which other vendors, aggregated from every review's switching data.

  _Use this for a whole-category view of who's winning and losing share. For a single named pair, use battlecard instead — it's faster and more readable for two products._

  ```bash
  g2-pp-cli categories switching-matrix it-infrastructure-monitoring --json
  ```
- **`products feature-compare`** — Compare feature-level satisfaction ratings across two or more named products in one heatmap.

  _Use for a deep feature-by-feature comparison across two or more named products. For a full narrative comparison of one target vs one incumbent, use battlecard instead._

  ```bash
  g2-pp-cli products feature-compare my-observability-platform solarwinds-observability-cloud datadog --json
  ```

### Market landscape
- **`categories market-map`** — Plot every vendor in a category by satisfaction vs review-count maturity to build a self-derived market landscape.

  _Use this when scoping category entry or sizing a competitive landscape. This is a locally-computed proxy, not G2's official paid Grid quadrant — for that, use reports <product_id> (entitlement-gated)._

  ```bash
  g2-pp-cli categories market-map it-infrastructure-monitoring --json
  ```
- **`products segment-trend`** — Track a product's satisfaction trend broken out by company size segment (Small-Business, Mid-Market, Enterprise) across repeated syncs.

  _Use when a product's overall rating looks stable but you suspect one segment is souring. For unsegmented rating history, use product-ratings <product_id> instead._

  ```bash
  g2-pp-cli products segment-trend solarwinds-observability-cloud --segment enterprise --json
  ```
- **`boards digest`** — Get a current-state summary of every product on a saved G2 Research Board, highlighting what changed since the last sync. Known gap: requires G2OAuth in addition to a bearer token; expect 401/403 until implemented.

  _Use this for a weekly check-in on a saved competitor watchlist instead of re-reading each product page from memory._

  ```bash
  g2-pp-cli boards digest my-watchlist-board --json
  ```

## Recipes

### Validate a new product idea against an incumbent

```bash
g2-pp-cli battlecard my-new-product solarwinds-observability-cloud --json --select target.star_rating,incumbent.star_rating,switching_summary
```

Pulls a narrowed battlecard view — just the headline ratings and switching summary — for a quick go/no-go read.

### Find every vendor in a category before entering it

```bash
g2-pp-cli categories market-map it-infrastructure-monitoring --json
```

Lists every vendor in the category with satisfaction-vs-maturity positioning, computed entirely from local synced data.

### Track a competitor's segment-level satisfaction over time

```bash
g2-pp-cli sync --resources reviews --since 30d && g2-pp-cli products segment-trend solarwinds-observability-cloud --segment enterprise --json
```

Syncs recent reviews then reports the Enterprise-segment satisfaction trend, which the aggregate star rating hides.

### Compare feature-level ratings across three competitors

```bash
g2-pp-cli products feature-compare my-observability-platform solarwinds-observability-cloud datadog --json
```

Produces a per-feature heatmap for a positioning deck, drawn from market_intelligence review data.

### Check what changed on your watchlist this week

```bash
g2-pp-cli boards digest my-watchlist-board --json
```

Summarizes current ratings/review-count movement for every product on a saved G2 Research Board.

## Usage

Run `g2-pp-cli --help` for the full command reference and flag list.

## Paths & environment variables

This CLI separates local files into four path kinds:

| Kind | Contents |
|------|----------|
| `config` | User-editable settings such as `config.toml` and saved profiles |
| `data` | Durable local data: `credentials.toml`, `data.db`, cookies, browser-session proof files, and other auth sidecars |
| `state` | Runtime state such as persisted queries, jobs, and `teach.log` |
| `cache` | Regenerable HTTP/cache files |

Each kind resolves independently. The ladder is:

1. Per-kind env var: `G2_CONFIG_DIR`, `G2_DATA_DIR`, `G2_STATE_DIR`, or `G2_CACHE_DIR`
2. `--home <dir>` for this invocation
3. `G2_HOME` for a flat relocated root
4. XDG env vars: `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`, `XDG_CACHE_HOME`
5. Platform defaults matching existing installs

For containers and agent sandboxes, prefer a single relocated root:

```bash
export G2_HOME=/srv/g2
g2-pp-cli doctor
```

Under `G2_HOME=/srv/g2`, the four dirs resolve to `/srv/g2/config`, `/srv/g2/data`, `/srv/g2/state`, and `/srv/g2/cache`.

MCP servers do not receive CLI flags from the host. Put relocation in the host `env` block:

```json
{
  "mcpServers": {
    "g2": {
      "command": "g2-pp-mcp",
      "env": {
        "G2_HOME": "/srv/g2"
      }
    }
  }
}
```

Precedence matters in fleets: an ambient per-kind variable such as `G2_DATA_DIR` overrides an explicit `--home` for that kind. Use `G2_HOME` or the per-kind variables for durable fleet relocation; treat `--home` as the weaker per-invocation lever.

Relocation is one-way. Unsetting `G2_HOME` does not move files back to platform defaults, and `doctor` cannot find credentials left under a former root. Move the files manually before unsetting relocation variables.

Existing installs keep working because the platform-default rung matches the legacy layout. On the first auth write, stored secrets leave `config.toml` and are consolidated into `credentials.toml` under the data directory. Run `g2-pp-cli doctor --fail-on warn` to check path and credential-location warnings in automation.

## Commands

### buyer-intent

Manage buyer intent

- **`g2-pp-cli buyer-intent`** - **Requires `buyer_intent.read` scope.**

Query buyer intent data across one or more products in a single request.
Pass product_id to specify which products, or omit to use your assigned products.
Supports multi-product queries — the data is not scoped to a single subject product.

Known gap: requires G2OAuth in addition to a bearer token; see [Known Gaps](#known-gaps).

### categories

Manage categories

- **`g2-pp-cli categories get`** - **No scope required.**
- **`g2-pp-cli categories get-all-category-features`** - List all category product features grouped by category
- **`g2-pp-cli categories get-category`** - Shows a single category

### data-solutions

Manage data solutions

- **`g2-pp-cli data-solutions`** - **Requires `ds_reviews.read` scope.**


**⚠️ BETA API**: This endpoint is a beta endpoint and it definition might change by the official release.

### market-signals

Manage market signals

- **`g2-pp-cli market-signals`** - **Requires `market_signals.read` scope.**

Retrieve buyer intent signals (interactions) for specific categories.

Returns one result per buyer intent interaction within the specified date range.
Each interaction includes the category UUID, company name, and domain.

If no dates are provided, defaults to today for both start and end date.

Results are paginated using cursor-based pagination (default 25, max 100 per page).

Known gap: requires G2OAuth in addition to a bearer token; see [Known Gaps](#known-gaps).

### organization

Manage organization


### partners

Manage partners


### product-mappings

Manage product mappings

- **`g2-pp-cli product-mappings create`** - Create a product mapping
- **`g2-pp-cli product-mappings get`** - List of product mappings
- **`g2-pp-cli product-mappings update`** - Update a product mapping

### product-ratings

Manage product ratings

- **`g2-pp-cli product-ratings <product_id>`** - **Requires `products.ratings.read` scope.**

### products

Manage products

- **`g2-pp-cli products get`** - **Requires `products.read` scope.**
- **`g2-pp-cli products get-all-features`** - List all product features grouped by product
- **`g2-pp-cli products get-productid`** - **Requires `products.read` scope.**

### questions

Manage questions

- **`g2-pp-cli questions get`** - **Requires `questions.read` scope.**
- **`g2-pp-cli questions get-id`** - **Requires `questions.read` scope.**

### reports

Manage reports

- **`g2-pp-cli reports <product_id>`** - **Requires `reports.read` scope.**

### sandbox

Manage sandbox

- **`g2-pp-cli sandbox <subject_product_id>`** - **No scope is required to access this sandbox endpoint**

**⚠️ Sandbox API**: This endpoint is a sandbox endpoint and is data limited. Only data between 6 months to 1 year ago will be available.

Query buyer intent data using an analytical query interface.

## Query Language

This endpoint uses an OLAP-style query language that supports:
- **Dimensions**: Group and categorize data (e.g., company_name, company_domain, day)
- **Measures**: Aggregate numerical values (e.g., total_activity, visitor_count)
- **Filters**: Apply conditions to limit results

### Filter Operators
Filters use the format `dimension_filters[name_suffix]` where `name`
is the dimension name and `suffix` indicates the operation:

- `_eq`: Equals (exact match)
- `_not_eq`: Not equals
- `_cont`: Contains (substring match)
- `_not_cont`: Does not contain
- `_gt`: Greater than
- `_gteq`: Greater than or equal
- `_lt`: Less than
- `_lteq`: Less than or equal
- `_present`: Field has a value
- `_empty`: Field is empty

### Time Series vs Aggregated Data
- **Aggregated**: Request dimensions without `day` for company-level summaries
- **Time Series**: Include `day` dimension for daily breakdowns over time

### Sorting Results
Use the `sort` parameter to order results by any dimension or measure:
- **Ascending**: `sort=company_name` or `sort=total_activity`
- **Descending**: `sort=-company_intent_score` (prefix with `-`)
- **Default**: Results are sorted by `-company_intent_score` (highest intent first)

Available sort fields include all dimensions and measures listed above.

### Examples
- Company summary: `dimensions=company_name,company_domain&measures=total_activity`
- Time series: `dimensions=company_name,day&measures=company_intent_score`
- Filtered: `dimension_filters[company_name_cont]=Acme&dimensions=company_name`
- Sorted by activity: `dimensions=company_name&measures=total_activity&sort=-total_activity`

### screenshots

Manage screenshots

- **`g2-pp-cli screenshots get`** - **Requires `screenshots.read` scope.**
- **`g2-pp-cli screenshots get-id`** - **Requires `screenshots.read` scope.**

### user

Manage user

- **`g2-pp-cli user`** - Returns the currently authenticated user.

### users

Manage users

- **`g2-pp-cli users add-product-to-research-board`** - Add a product to a research board
- **`g2-pp-cli users batch-add-products-to-research-board`** - Add multiple products to a research board
- **`g2-pp-cli users batch-remove-products-from-research-board`** - Remove multiple products from a research board
- **`g2-pp-cli users create-research-board`** - Create a research board
- **`g2-pp-cli users delete-research-board`** - Delete a research board
- **`g2-pp-cli users get-current-product-review`** - **⚠️ G2 is currently restricting access to this endpoint.**
This endpoint retrieves the review for a specific product owned by the current user.
- **`g2-pp-cli users get-current-products`** - **⚠️ G2 is currently restricting access to this endpoint.**
This endpoint shows subscription-specific product information, of
products that the current account has ownership of.
- **`g2-pp-cli users get-research-board`** - Get a research board
- **`g2-pp-cli users list-research-board-products`** - List products on a research board
- **`g2-pp-cli users list-research-boards`** - List research boards for current user
- **`g2-pp-cli users remove-product-from-research-board`** - Remove a product from a research board
- **`g2-pp-cli users submit-current-product-review`** - **⚠️ G2 is currently restricting access to this endpoint.**
 This endpoint allows the user to submit or update a review for a specific product.
 The review is based on predefined questions and answers.'
- **`g2-pp-cli users update-research-board`** - Update a research board

### vendors

Manage vendors

- **`g2-pp-cli vendors get`** - **Requires `vendors.read` scope.**
- **`g2-pp-cli vendors get-id`** - **Requires `vendors.read` scope.**


## Output Formats

```bash
# Human-readable table (default in terminal, JSON when piped)
g2-pp-cli categories get

# JSON for scripting and agents
g2-pp-cli categories get --json

# Filter to specific fields
g2-pp-cli categories get --json --select id,name,status

# Dry run — show the request without sending
g2-pp-cli categories get --dry-run

# Agent mode — JSON + compact + no prompts in one flag
g2-pp-cli categories get --agent
```

## Agent Usage

This CLI is designed for AI agent consumption:

- **Non-interactive** - never prompts, every input is a flag
- **Pipeable** - `--json` output to stdout, errors to stderr
- **Filterable** - `--select id,name` returns only fields you need
- **Previewable** - `--dry-run` shows the request without sending
- **Explicit retries** - add `--idempotent` to create retries and add `--ignore-missing` to delete retries when a no-op success is acceptable
- **Confirmable** - `--yes` for explicit confirmation of destructive actions
- **Piped input** - write commands can accept structured input when their help lists `--stdin`
- **Offline-friendly** - sync/search commands can use the local SQLite store when available
- **Agent-safe by default** - no colors or formatting unless `--human-friendly` is set

Exit codes: `0` success, `2` usage error, `3` not found, `4` auth error, `5` API error, `6` partial failure, `7` rate limited, `10` config error.

## Runtime Endpoint

This CLI resolves endpoint placeholders at runtime, so one installed binary can target different tenants or API versions without regeneration.

Endpoint environment variables:
- `G2_DEFAULT_HOST` resolves `{defaultHost}`
- `G2_SUBJECT_PRODUCT_ID` resolves `{subject_product_id}`

Base URL: `https://{defaultHost}`

## Health Check

```bash
g2-pp-cli doctor
```

Verifies configuration, credentials, and connectivity to the API.

## Configuration

Run `g2-pp-cli doctor` to see the resolved config, data, state, and cache directories. The platform-default config path is `~/.config/g2-pp-cli/config.toml`; `--home`, `G2_HOME`, and per-kind env vars can relocate it.

Static request headers can be configured under `headers`; per-command header overrides take precedence.

Environment variables:

| Name | Kind | Required | Description |
| --- | --- | --- | --- |
| `G2_DEFAULT_HOST` | endpoint | Yes |  |
| `G2_SUBJECT_PRODUCT_ID` | endpoint | Yes |  |
| `G2_API_TOKEN` | per_call | No | Set to your API credential. |
| `G2_ACCOUNT_APITOKEN` | per_call | No | Set to your API credential. |

### agentcookie (optional)

If you use agentcookie to sync secrets across machines, this CLI auto-adopts agentcookie-managed credentials with no extra setup. When the daemon writes to this CLI's config, `g2-pp-cli doctor` reports `agentcookie: detected` and `auth-status` labels the source as `agentcookie`. Skip this section if you don't use agentcookie - the CLI works the same as any other.

## Known Gaps

**G2OAuth (user-scoped OAuth2 login) is not implemented.** G2's official spec requires it, alongside a valid `G2_API_TOKEN`, for a specific set of "current user" endpoints: `user`, `users me products`, `boards` (research boards), `buyer-intent`, and `market-signals`. These endpoints ask "which authenticated human is asking," which a bearer token alone can't answer — G2's spec requires a real browser-based OAuth login (`openid`+`profile` scopes) for them. This CLI implements bearer-token (`AccountAPIToken`) auth only; a full OAuth2 authorization-code + PKCE flow (browser redirect, local callback listener, token exchange/refresh, secure storage) is a genuine architecture addition, not a small fix.

**Practical effect:** `boards digest` and the `buyer-intent`/`market-signals` commands will likely 401/403 even with a valid `G2_API_TOKEN`, until G2OAuth support ships. All other commands (products, reviews, competitors, ratings, categories, vendors, the battlecard/switching-matrix/feature-compare/market-map/segment-trend transcendence features) work with `G2_API_TOKEN` alone.

## Troubleshooting
**Authentication errors (exit code 4)**
- Run `g2-pp-cli doctor` to check credentials
- Verify the environment variable is set: `echo $G2_API_TOKEN`
**Not found errors (exit code 3)**
- Check the resource ID is correct
- Run the `list` command to see available items

### API-specific
- **401 Bad Credentials on every request** — Set G2_API_TOKEN to a valid Bearer token from your G2 Developer Portal / account team. A self-serve-looking token page does not guarantee working API access without a paid subscription.
- **403 on grid-report, buyer-intent, or market-signals commands** — These require additional G2 entitlements beyond a base API token (Grid quadrant access, Buyer Intent licensing). Run g2-pp-cli whoami --json and check with your G2 account team which entitlements are active.
- **403 on data-solutions reviews command** — The Data Solutions endpoint is in beta and requires the ds_reviews.read scope specifically — check with your G2 account team.
- **429 or requests suddenly failing** — G2's API has a global rate limit of 100 requests/sec; exceeding it triggers a 60-second lockout. Reduce --max-pages or add delay between sync runs.
- **battlecard or market-map commands return empty** — Run sync --resources products,reviews,categories first — these commands read from the local store, not live API calls.
