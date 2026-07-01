## Customer model

**Dana Ruiz — Competitive Intelligence Lead, Series-B observability startup**
Today, without this CLI, Dana validates new product ideas against incumbents by manually pulling G2 profile pages into a spreadsheet, copy-pasting star ratings and a handful of review snippets, and eyeballing whether the story holds up. There is no systematic way to see satisfaction broken out by company size or to know who is actually switching away from the incumbent.
Weekly ritual: every Monday she preps a slide or two for the product/positioning sync — this week it's "does our AI-enabled observability angle actually beat SolarWinds," next week it'll be a different incumbent. She wants one command that produces the whole comparison, not five browser tabs.
Frustration: G2's own website buries the switching data (`switched_from_products`) and segment breakdowns behind pagination and UI clicks she can't script; by the time she's assembled a comparable dataset by hand the meeting has already happened.

**Priya Anand — Sales Enablement Manager, same company**
Today she gets ad-hoc Slack pings from AEs mid-deal asking "what do reviewers say is bad about SolarWinds for Enterprise customers" and she has no fast way to answer beyond searching G2's site and hoping the free-text search surfaces something relevant.
Weekly ritual: she refreshes the team's battlecard doc weekly ahead of pipeline review, pulling fresh review quotes and rating deltas so reps aren't citing stale numbers in live calls.
Frustration: the battlecard is always a snapshot in time built from manual research: by the time it's socialized to the team, ratings have moved and she has no lightweight way to detect that drift before an AE gets caught out.

**Marcus Webb — Product Marketing Manager evaluating category entry**
Today, before greenlighting entry into a new category, Marcus tries to map "who else plays here" by clicking through G2's category pages one vendor at a time, jotting down review counts and star ratings as a rough proxy for how crowded and mature the space is.
Weekly ritual: during active market-sizing work he revisits the category page weekly to see if new vendors have shown up or existing ones have moved, since G2 doesn't email him a diff.
Frustration: there's no way to see feature-level comparison across many vendors in a category at once — he has to open each product's review page individually and mentally aggregate feature-level sentiment, which doesn't scale past 3-4 products.

**Tom Okafor — Growth Marketer, owns his own company's G2 vendor presence**
Today Tom checks his own product's G2 profile sporadically to see if the star rating moved, but he has no visibility into whether a specific segment (e.g., Enterprise buyers) is souring on the product while another segment (SMB) is happy — the aggregate rating hides that.
Weekly ritual: he maintains a saved G2 Research Board of his own product plus close competitors and glances at it weekly to see if anything material changed before it becomes a renewal-season surprise.
Frustration: the Research Board is just a static list of products on G2's site — it doesn't tell him anything is different since last week, so the weekly glance is really a weekly re-read of numbers he half-remembers from last time.

## Candidates (pre-cut)

| Candidate | Command | Description | Persona | Source | Long Description |
|---|---|---|---|---|---|
| Battlecard generator | `g2 battlecard <target> <incumbent>` | One-shot competitive battlecard: ratings, segment breakdown, switching flow, review-count maturity proxy for target vs incumbent | Dana, Priya | (a)(e) | none (defined at cut) |
| Switching-flow matrix | `g2 categories switching-matrix <category-id>` | Category-wide who's-losing-customers-to-whom graph built from `switched_from_products` across all reviews in a category | Dana | (b)(e) | none (defined at cut) |
| Segment satisfaction trend | `g2 products segment-trend <id>` | Per-segment (SMB/Mid-Market/Enterprise) satisfaction trend for a product across sync snapshots | Tom | (b)(c) | none (defined at cut) |
| Feature-rating comparison heatmap | `g2 products feature-compare <id1> <id2> [...]` | Cross-product heatmap of `feature_ratings` extracted from the market_intelligence review serializer | Marcus, Dana | (b)(e) | none (defined at cut) |
| Category market-map & maturity benchmark | `g2 categories market-map <category-id>` | Local positioning report: every vendor in a category plotted by satisfaction vs review-count maturity proxy | Marcus | (b)(c) | none (defined at cut) |
| Research board digest | `g2 boards digest <board-id>` | Current-state summary (ratings, review-count movement) for every product on a saved Research Board | Tom | (c) | none |
| Competitor snapshot diff | `g2 products competitor-diff <id>` | Diffs a product's competitor list between two sync snapshots to flag new/dropped competitors | Tom | (c) | none |
| Credit budget estimator | `g2 account estimate-cost --resources <csv> --max-pages <int>` | Predicts credit cost of a planned sync before running it | Marcus, Dana, Tom, Priya | (a) | none |
| Review objection keyword frequency | `g2 reviews objections <id> --keyword <term>` | Frequency count of a keyword across a product's review cons text, segmented | Priya | (a) | none |
| NPS delta (reviews vs integration reviews) | `g2 products nps-compare <id>` | Compares NPS implied by standard reviews vs the dedicated integration_reviews NPS field for the same product | Dana | (c) | none |
| Entitlement capability probe | `g2 doctor entitlements` | Fans out probe calls across grid-reports/market-signals to report which gated resources the current token can access | Dana | (a) | none |
| Review velocity alert | `g2 reviews velocity <id> --since <duration>` | Count of new reviews for a product since a given duration | Priya | (c) | none |

## Survivors and kills

### Survivors

| # | Feature | Command | Score | Buildability | How It Works | Evidence | Persona Served | Long Description |
|---|---------|---------|-------|--------------|--------------|----------|-----------------|-------------------|
| 1 | Battlecard generator | `g2 battlecard <target> <incumbent>` | 9/10 | hand-code | Joins locally-synced `products`, `product_ratings`, `reviews` (market_intelligence fields: `switched_from_products`, `feature_ratings`, `company_segment_name`), and `competitors` tables for a target/incumbent pair into one comparison table — no single endpoint returns this shape | Brief User Vision section names this exact workflow verbatim and Build Priorities #3 lists "competitive battlecard generator" explicitly | Dana, Priya | Use for a single target-vs-incumbent narrative. For a category-wide (many-to-many) switching graph use `categories switching-matrix` instead; for N-product feature-level deep-dives use `products feature-compare` instead. |
| 2 | Switching-flow matrix | `g2 categories switching-matrix <category-id>` | 9/10 | hand-code | Aggregates the `switched_from_products` field across every review of every product in a category (joined via `categories`→`products`→`reviews`) into a many-to-many win/loss graph, something no single endpoint computes | Top Workflows #3 calls `switched_from_products` "the single richest field for who is losing customers to whom"; Build Priorities #3 lists "switching-flow matrix" explicitly | Dana | Use for a whole-category graph of who's losing share to whom. For a single named pair (my product vs one incumbent) use `battlecard` instead — it is faster and more readable for two products. |
| 3 | Segment satisfaction trend | `g2 products segment-trend <id>` | 6/10 | hand-code | Aggregates locally-synced `reviews.company_segment` + star ratings across repeated sync timestamps into a per-segment trend line — distinct data source from the `product_ratings` endpoint snapshot drift already covered by the base `products ratings` command | Table Stakes/Data Layer sections call out "segment/NPS/industry filtering preserved locally for offline compound queries" as a build priority | Tom | Use for per-segment (SMB/Mid-Market/Enterprise) trend of a single product. For the product's overall 7-sub-score snapshot history (unsegmented) use `products ratings <id>` instead. |
| 4 | Feature-rating comparison heatmap | `g2 products feature-compare <id1> <id2> [...]` | 9/10 | hand-code | Extracts and aggregates the nested `feature_ratings` field from the market_intelligence review serializer across N products' locally-synced reviews into a per-feature comparison table — no endpoint pre-aggregates this across products | User Vision names "feature-level comparison" explicitly as a required battlecard-deck component; Top Workflows #3 names `feature_ratings` as part of the market_intelligence serializer | Marcus, Dana | Use for a deep feature-by-feature comparison across two or more named products. For a full narrative comparison of one target vs one incumbent (ratings + switching + features combined) use `battlecard` instead. |
| 5 | Category market-map & maturity benchmark | `g2 categories market-map <category-id>` | 8/10 | hand-code | Joins `categories`→`products`→`product_ratings`+review counts locally to compute a self-derived satisfaction-vs-market-presence positioning table and category maturity stats, distinct from G2's own paid Grid® quadrant scores | Top Workflows #4 and Build Priorities #3 both name "category market-map" explicitly; User Vision names "market presence proxy" and "category landscape" | Marcus | This is a locally-computed positioning proxy (satisfaction vs review-count maturity), NOT G2's official paid Grid® quadrant. For official Grid quadrant scores (entitlement-gated) use `products grid-report <id>` instead. |
| 6 | Research board digest | `g2 boards digest <board-id>` | 6/10 | hand-code | Joins the locally-mirrored board/board-product membership table with `products` and `product_ratings` to produce a current-state summary row per board member, reusing data already pulled by the absorbed Research Boards CRUD commands | Table Stakes names Research Boards as a table-stakes feature; Product Thesis calls out "track satisfaction drift over time via repeated syncs" as a differentiator only a local mirror enables | Tom | none |

### Killed candidates

| Feature | Kill reason | Closest-surviving-sibling |
|---|---|---|
| Competitor snapshot diff | Low weekly-use likelihood (competitor lists change rarely) and no direct evidence in the brief of demand; scores 4/10 (domain fit 1, user pain 1, build feasibility 2, research backing 0) | Battlecard (competitor list is already surfaced fresh in each battlecard run) |
| Credit budget estimator | No documented per-endpoint credit-cost formula in the spec to predict against — any prediction would be hardcoded guesswork, failing the reimplementation check; low verifiability without a live token this session | Board digest / `account credits` (absorbed item 17 already gives reactive usage visibility) |
| Review objection keyword frequency | Thin wrapper/rename of the already-absorbed local FTS5 review search (item 4's added value); no new transcendence beyond a keyword filter | Battlecard (surfaces representative review signal as part of the comparison already) |
| NPS delta (reviews vs integration reviews) | Speculative pain with no brief evidence, niche dataset (integration reviews are sparse per product); scores 2/10 (domain fit 1, user pain 0, build feasibility 1, research backing 0) | Battlecard (both review types already land in the local store it draws from) |
| Entitlement capability probe | Thin wrapper around the same auth/entitlement checks the framework's generated `whoami`/doctor-style command already performs; no local join or cross-source synthesis | `whoami` (absorbed item 18) |
| Review velocity alert | Pure reframe of existing framework primitives (`sync --since` plus `analytics --type reviews --group-by <date-field>`); no hand-coded value beyond flags already in the vocabulary | Segment satisfaction trend (covers time-series review signal with genuine local aggregation) |
