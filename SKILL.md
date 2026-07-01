---
name: pp-g2
description: "Turn G2's official review and ratings API into instant competitive battlecards, switching-flow graphs, and category market maps — not just endpoint mirrors. Trigger phrases: `check G2 reviews for`, `compare us to our competitor on G2`, `build a battlecard against`, `how do we stack up against`, `validate my product idea against`, `use G2`, `run g2`."
author: "joshbain01"
license: "Apache-2.0"
argument-hint: "<command> [args] | install cli|mcp"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - g2-pp-cli
    install:
      - kind: go
        bins: [g2-pp-cli]
        module: github.com/mvanhorn/printing-press-library/library/marketing/g2/cmd/g2-pp-cli
---

# G2 — Printing Press CLI

## Prerequisites: Install the CLI

This skill drives the `g2-pp-cli` binary. **You must verify the CLI is installed before invoking any command from this skill.** If it is missing, install it first:

1. Install via the Printing Press installer. It defaults binaries to `$HOME/.local/bin` on macOS/Linux and `%LOCALAPPDATA%\Programs\PrintingPress\bin` on Windows:
   ```bash
   npx -y @mvanhorn/printing-press-library install g2 --cli-only
   ```
2. Verify: `g2-pp-cli --version`
3. Ensure the reported install directory is on `$PATH` for the agent/runtime that will invoke this skill.

If the `npx` install fails (no Node, offline, etc.), fall back to a direct Go install (requires Go 1.26.4 or newer). This installs into `$GOPATH/bin` (default `$HOME/go/bin`), so add that directory to `$PATH` instead:

```bash
go install github.com/mvanhorn/printing-press-library/library/marketing/g2/cmd/g2-pp-cli@latest
```

If `--version` reports "command not found" after install, the runtime cannot see the binary directory on `$PATH`. Do not proceed with skill commands until verification succeeds.

G2's Data API gives you products, ratings, segmented reviews, and switching data — but only one product idea's worth of research at a time via the web UI. This CLI mirrors it locally so you can join across products, categories, and syncs to answer the marketing-research question that actually matters: does the market data support or challenge my new product idea against a named incumbent.

## When to Use This CLI

Use this CLI when doing marketing or product-positioning research that needs G2's ratings and review data joined across multiple products or an entire category — validating a new product idea against a named incumbent, building a sales battlecard, or mapping a category's competitive landscape. It's the right tool whenever the question is comparative ('how do we stack up against X') rather than a single product lookup.

## Anti-triggers

Do not use this CLI for:
- Do not use this CLI to scrape or reverse-engineer www.g2.com's consumer web pages — it only talks to the official data.g2.com API and requires a real token.
- Do not use this CLI for writing/submitting reviews on behalf of end users — the review-submission endpoint exists in the spec but is out of scope for a competitive-research tool.
- Do not use this CLI as a source of real-time buyer-intent lead scoring for sales outreach without confirming your G2 plan includes Buyer Intent entitlements — free-tier tokens will get 403s.
- Do not treat the locally-computed category market-map as G2's official paid Grid quadrant score — they are different calculations; use reports <product_id> for the official (entitlement-gated) Grid data.

## Unique Capabilities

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

## Command Reference

**buyer-intent** — Manage buyer intent (known gap: requires G2OAuth in addition to a bearer token — see README Known Gaps)

- `g2-pp-cli buyer-intent` — **Requires `buyer_intent.read` scope.** Query buyer intent data across one or more products in a single request.

**categories** — Manage categories

- `g2-pp-cli categories get` — **No scope required.**
- `g2-pp-cli categories get-all-category-features` — List all category product features grouped by category
- `g2-pp-cli categories get-category` — Shows a single category

**data-solutions** — Manage data solutions

- `g2-pp-cli data-solutions` — **Requires `ds_reviews.read` scope.

**market-signals** — Manage market signals (known gap: requires G2OAuth in addition to a bearer token — see README Known Gaps)

- `g2-pp-cli market-signals` — **Requires `market_signals.read` scope.** Retrieve buyer intent signals (interactions) for specific categories.

**organization** — Manage organization


**partners** — Manage partners


**product-mappings** — Manage product mappings

- `g2-pp-cli product-mappings create` — Create a product mapping
- `g2-pp-cli product-mappings get` — List of product mappings
- `g2-pp-cli product-mappings update` — Update a product mapping

**product-ratings** — Manage product ratings

- `g2-pp-cli product-ratings <product_id>` — **Requires `products.ratings.read` scope.**

**products** — Manage products

- `g2-pp-cli products get` — **Requires `products.read` scope.**
- `g2-pp-cli products get-all-features` — List all product features grouped by product
- `g2-pp-cli products get-productid` — **Requires `products.read` scope.**

**questions** — Manage questions

- `g2-pp-cli questions get` — **Requires `questions.read` scope.**
- `g2-pp-cli questions get-id` — **Requires `questions.read` scope.**

**reports** — Manage reports

- `g2-pp-cli reports <product_id>` — **Requires `reports.read` scope.**

**sandbox** — Manage sandbox

- `g2-pp-cli sandbox <subject_product_id>` — **No scope is required to access this sandbox endpoint** **⚠️ Sandbox API**

**screenshots** — Manage screenshots

- `g2-pp-cli screenshots get` — **Requires `screenshots.read` scope.**
- `g2-pp-cli screenshots get-id` — **Requires `screenshots.read` scope.**

**user** — Manage user

- `g2-pp-cli user` — Returns the currently authenticated user.

**users** — Manage users

- `g2-pp-cli users add-product-to-research-board` — Add a product to a research board
- `g2-pp-cli users batch-add-products-to-research-board` — Add multiple products to a research board
- `g2-pp-cli users batch-remove-products-from-research-board` — Remove multiple products from a research board
- `g2-pp-cli users create-research-board` — Create a research board
- `g2-pp-cli users delete-research-board` — Delete a research board
- `g2-pp-cli users get-current-product-review` — **⚠️ G2 is currently restricting access to this endpoint.
- `g2-pp-cli users get-current-products` — **⚠️ G2 is currently restricting access to this endpoint.
- `g2-pp-cli users get-research-board` — Get a research board
- `g2-pp-cli users list-research-board-products` — List products on a research board
- `g2-pp-cli users list-research-boards` — List research boards for current user
- `g2-pp-cli users remove-product-from-research-board` — Remove a product from a research board
- `g2-pp-cli users submit-current-product-review` — **⚠️ G2 is currently restricting access to this endpoint.
- `g2-pp-cli users update-research-board` — Update a research board

**vendors** — Manage vendors

- `g2-pp-cli vendors get` — **Requires `vendors.read` scope.**
- `g2-pp-cli vendors get-id` — **Requires `vendors.read` scope.**


### Finding the right command

When you know what you want to do but not which command does it, ask the CLI directly:

```bash
g2-pp-cli which "<capability in your own words>"
```

`which` resolves a natural-language capability query to the best matching command from this CLI's curated feature index. Exit code `0` means at least one match; exit code `2` means no confident match — fall back to `--help` or use a narrower query.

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

## Auth Setup

G2's Developer Portal presents a self-serve 'create token' flow, but real access to product/review/Buyer Intent data requires an active G2 commercial subscription (e.g. G2 Marketing Solutions) — it is not a free anonymous-signup API. Set `G2_API_TOKEN` to your Bearer token once you have one from your G2 account team or the Developer Portal. Some resources (Grid reports, Buyer Intent/Market Signals, the beta Data Solutions endpoint) require additional entitlements beyond a base token and will return an honest 403 if your plan doesn't include them.

Run `g2-pp-cli doctor` to verify setup.

## Agent Mode

Add `--agent` to any command. Expands to: `--json --compact --no-input --no-color --yes`.

- **Pipeable** — JSON on stdout, errors on stderr
- **Filterable** — `--select` keeps a subset of fields. Dotted paths descend into nested structures; arrays traverse element-wise. Critical for keeping context small on verbose APIs:

  ```bash
  g2-pp-cli categories get --agent --select id,name,status
  ```
- **Previewable** — `--dry-run` shows the request without sending
- **Offline-friendly** — sync/search commands can use the local SQLite store when available
- **Non-interactive** — never prompts, every input is a flag
- **Explicit retries** — use `--idempotent` only when an already-existing create should count as success, and use `--ignore-missing` only when a missing delete target should count as success

### Response envelope

Commands that read from the local store or the API wrap output in a provenance envelope:

```json
{
  "meta": {"source": "live" | "local", "synced_at": "...", "reason": "..."},
  "results": <data>
}
```

Parse `.results` for data and `.meta.source` to know whether it's live or local. A human-readable `N results (live)` summary is printed to stderr only when stdout is a terminal AND no machine-format flag (`--json`, `--csv`, `--compact`, `--quiet`, `--plain`, `--select`) is set — piped/agent consumers and explicit-format runs get pure JSON on stdout.

## Paths and state

Agents should treat the CLI's path resolver as part of the runtime contract:

- Use `--home <dir>` for one invocation, or set `G2_HOME=<dir>` to relocate all four path kinds under one root.
- Use per-kind env vars only when a specific kind must diverge: `G2_CONFIG_DIR`, `G2_DATA_DIR`, `G2_STATE_DIR`, `G2_CACHE_DIR`.
- Resolution order is per-kind env var, `--home`, `G2_HOME`, XDG (`XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`, `XDG_CACHE_HOME`), then platform defaults.
- `config` contains settings like `config.toml` and profiles. `data` contains `credentials.toml`, `data.db`, cookies, and auth sidecars. `state` contains persisted queries, jobs, and `teach.log`. `cache` contains regenerable HTTP/cache files.
- Stored secrets live in `credentials.toml` under the data dir. Existing legacy `config.toml` secrets are read for compatibility and leave `config.toml` on the first auth write.
- Run `g2-pp-cli doctor --fail-on warn` to surface path and credential-location warnings. `agent-context` exposes a schema v4 `paths` block for agents that need the resolved dirs.
- For MCP, pass relocation through the MCP host config. The MCP binary does not inherit CLI flags:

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

Fleet precedence: an inherited per-kind env var overrides an explicit `--home` for that kind. Use `G2_HOME` or per-kind vars as durable fleet levers, and use `--home` only for a single invocation. Relocation is not reversible by unsetting env vars; move files manually before clearing `G2_HOME`, or `doctor` will not find credentials left under the former root.

## Agent Feedback

When you (or the agent) notice something off about this CLI, record it:

```
g2-pp-cli feedback "the --since flag is inclusive but docs say exclusive"
g2-pp-cli feedback --stdin < notes.txt
g2-pp-cli feedback list --json --limit 10
```

Entries are stored locally as `feedback.jsonl` under the resolved data dir. They are never POSTed unless `G2_FEEDBACK_ENDPOINT` is set AND either `--send` is passed or `G2_FEEDBACK_AUTO_SEND=true`. Default behavior is local-only.

Write what *surprised* you, not a bug report. Short, specific, one line: that is the part that compounds.

## Output Delivery

Every command accepts `--deliver <sink>`. The output goes to the named sink in addition to (or instead of) stdout, so agents can route command results without hand-piping. Three sinks are supported:

| Sink | Effect |
|------|--------|
| `stdout` | Default; write to stdout only |
| `file:<path>` | Atomically write output to `<path>` (tmp + rename) |
| `webhook:<url>` | POST the output body to the URL (`application/json` or `application/x-ndjson` when `--compact`) |

Unknown schemes are refused with a structured error naming the supported set. Webhook failures return non-zero and log the URL + HTTP status on stderr.

## Named Profiles

A profile is a saved set of flag values, reused across invocations. Use it when a scheduled agent calls the same command every run with the same configuration - HeyGen's "Beacon" pattern.

```
g2-pp-cli profile save briefing --json
g2-pp-cli --profile briefing categories get
g2-pp-cli profile list --json
g2-pp-cli profile show briefing
g2-pp-cli profile delete briefing --yes
```

Explicit flags always win over profile values; profile values win over defaults. `agent-context` lists all available profiles under `available_profiles` so introspecting agents discover them at runtime.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 2 | Usage error (wrong arguments) |
| 3 | Resource not found |
| 4 | Authentication required |
| 5 | API error (upstream issue) |
| 7 | Rate limited (wait and retry) |
| 10 | Config error |

## Argument Parsing

Parse `$ARGUMENTS`:

1. **Empty, `help`, or `--help`** → show `g2-pp-cli --help` output
2. **Starts with `install`** → ends with `mcp` → MCP installation; otherwise → see Prerequisites above
3. **Anything else** → Direct Use (execute as CLI command with `--agent`)

## MCP Server Installation

1. Install the MCP server:
   ```bash
   go install github.com/mvanhorn/printing-press-library/library/marketing/g2/cmd/g2-pp-mcp@latest
   ```
2. Register with Claude Code:
   ```bash
   claude mcp add g2-pp-mcp -- g2-pp-mcp
   ```
3. Verify: `claude mcp list`

## Direct Use

1. Check if installed: `which g2-pp-cli`
   If not found, offer to install (see Prerequisites at the top of this skill).
2. Match the user query to the best command from the Unique Capabilities and Command Reference above.
3. Execute with the `--agent` flag:
   ```bash
   g2-pp-cli <command> [subcommand] [args] --agent
   ```
4. If ambiguous, drill into subcommand help: `g2-pp-cli <command> --help`.
