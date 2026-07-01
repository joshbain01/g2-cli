# G2 CLI Absorb Manifest

No competing wrapper/SDK/MCP ecosystem exists for G2's official `data.g2.com` API — the only existing "G2 tools" are unofficial HTML scrapers targeting the separate, Cloudflare-protected `www.g2.com` consumer site, which we are explicitly not following (see Reachability Risk in the brief). "Absorbed" here means full coverage of the official 44-endpoint spec plus the 1-endpoint beta Data Solutions spec; "Transcendence" is where the real differentiation is, per the user's stated marketing-research vision.

## Absorbed (full coverage of the official spec)

| # | Feature | Best Source | Our Implementation | Added Value |
|---|---------|-----------|-------------------|-------------|
| 1 | Browse/search products | G2 official API (spec) | `g2-pp-cli products list` / `products search` | Offline SQLite mirror, cross-field filter composition, FTS5 |
| 2 | Get product detail | G2 official API (spec) | `g2-pp-cli products get <id>` | Cached locally, joinable with ratings/reviews |
| 3 | Product ratings (7 sub-scores) | G2 official API (spec) | `g2-pp-cli products ratings <id>` | Local snapshot history across syncs (drift tracking) |
| 4 | Product reviews w/ segment/NPS/industry filters | G2 official API (spec) | `g2-pp-cli products reviews <id>` | Local FTS5 over review text, segment cross-tab |
| 5 | Integration reviews | G2 official API (spec) | `g2-pp-cli products integration-reviews <id>` | Same local store, joinable with primary reviews |
| 6 | Video reviews / videos | G2 official API (spec) | `g2-pp-cli products videos <id>` | Local catalog |
| 7 | Competitors per product | G2 official API (spec) | `g2-pp-cli products competitors <id>` | Feeds battlecard/market-map transcendence features |
| 8 | Categories + category features taxonomy | G2 official API (spec) | `g2-pp-cli categories list` / `categories get` / `categories features` | Local taxonomy cache for offline market mapping |
| 9 | Vendors | G2 official API (spec) | `g2-pp-cli vendors list` / `vendors get` | Local vendor registry |
| 10 | Questions | G2 official API (spec) | `g2-pp-cli products questions <id>` | Local Q&A cache |
| 11 | Screenshots/snippets/downloads/discussions | G2 official API (spec) | `g2-pp-cli products screenshots/snippets/downloads/discussions <id>` | Local asset index |
| 12 | Market signals / buyer intent | G2 official API (spec) | `g2-pp-cli market-signals list`, `products buyer-intent <id>` | Entitlement-gated; honest error surfacing when absent |
| 13 | Grid reports (quadrant) | G2 official API (spec) | `g2-pp-cli products grid-report <id>` | Entitlement-gated; honest error surfacing |
| 14 | Research boards CRUD | G2 official API (spec) | `g2-pp-cli boards list/create/add/remove/delete` | Local mirror of the user's own saved comparison lists; feeds transcendence row 6 |
| 15 | Product mappings (partner) | G2 official API (spec) | `g2-pp-cli product-mappings list/create/update` | Partner-realm; generated commands |
| 16 | Partner data subscriptions | G2 official API (spec) | `g2-pp-cli data-subscriptions list/create/delete` | Partner-realm; generated commands |
| 17 | Credit account + deductions | G2 official API (spec) | `g2-pp-cli account credits` / `account credit-history` | Local usage trend tracking across syncs |
| 18 | Current user | G2 official API (spec) | `g2-pp-cli whoami` | Standard doctor/auth-check support |
| 19 | Data Solutions enriched reviews (beta) | G2 official API (data_solutions.yaml, beta, needs `ds_reviews.read` scope) | (generated endpoint) `data_solutions reviews` | Flat-attribute enriched review data for the subset of users with the beta scope |

## Transcendence (only possible with our approach)

Produced by the mandatory novel-features subagent (customer pass → 12-candidate generate pass → adversarial cut). Full customer model, pre-cut candidate list, and kill reasons are preserved at `2026-07-01-074312-novel-features-brainstorm.md` for audit.

| # | Feature | Command | Score | Buildability | Why Only We Can Do This | Long Description |
|---|---------|---------|-------|--------------|--------------------------|-------------------|
| 1 | Battlecard generator | `battlecard <target> <incumbent>` | 9/10 | hand-code | Joins locally-synced products, ratings, reviews (switched_from_products, feature_ratings, company_segment_name), and competitors for a target/incumbent pair into one comparison — no single endpoint returns this shape. Directly the user's stated flagship workflow (AI observability platform vs SolarWinds). | Use for a single target-vs-incumbent narrative. For a category-wide switching graph use `categories switching-matrix` instead; for N-product feature-level deep-dives use `products feature-compare` instead. |
| 2 | Switching-flow matrix | `categories switching-matrix <category-id>` | 9/10 | hand-code | Aggregates `switched_from_products` across every review of every product in a category into a many-to-many win/loss graph — the richest field in the API for competitive displacement, unreachable via any single call. | Use for a whole-category graph of who's losing share to whom. For a single named pair use `battlecard` instead — faster and more readable for two products. |
| 3 | Segment satisfaction trend | `products segment-trend <id>` | 6/10 | hand-code | Aggregates locally-synced `reviews.company_segment` + star ratings across repeated sync timestamps into a per-segment trend line — a product's aggregate rating hides exactly this signal. | Use for per-segment (SMB/Mid-Market/Enterprise) trend of a single product. For the product's overall 7-sub-score snapshot history (unsegmented) use `products ratings <id>` instead. |
| 4 | Feature-rating comparison heatmap | `products feature-compare <id1> <id2> [...]` | 9/10 | hand-code | Extracts and aggregates the nested `feature_ratings` field from the market_intelligence review serializer across N products into a per-feature comparison table — no endpoint pre-aggregates this across products. | Use for a deep feature-by-feature comparison across two or more named products. For a full narrative comparison of one target vs one incumbent use `battlecard` instead. |
| 5 | Category market-map & maturity benchmark | `categories market-map <category-id>` | 8/10 | hand-code | Joins categories→products→ratings+review counts locally to compute a self-derived satisfaction-vs-market-presence positioning table, distinct from G2's own paid Grid® quadrant. | This is a locally-computed positioning proxy (satisfaction vs review-count maturity), NOT G2's official paid Grid® quadrant. For official Grid quadrant scores (entitlement-gated) use `products grid-report <id>` instead. |
| 6 | Research board digest | `boards digest <board-id>` | 6/10 | hand-code | Joins the locally-mirrored board/board-product membership table with products and ratings to produce a current-state summary per board member — turns a static G2 saved list into a "what changed since last week" tool. | none |

All 6 transcendence rows are shipping scope, approved at Phase Gate 1.5 below.
