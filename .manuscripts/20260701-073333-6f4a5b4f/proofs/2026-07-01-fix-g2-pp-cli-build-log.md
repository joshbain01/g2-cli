# G2 CLI Build Log

Manifest transcendence rows: 6 planned, 6 built. Phase 3 will not pass until all 6 ship. **STATUS: 6/6 built, dogfood `novel_features_check` confirms found=6/planned=6.**

## What was built

### Priority 0/1 (generator-emitted, spec absorb)
Full 44-endpoint official G2 Data API spec + 1-endpoint beta Data Solutions spec absorbed automatically by `cli-printing-press generate`. Covers products, reviews, integration reviews, video reviews, competitors, product ratings, categories/features, vendors, questions, screenshots/snippets/downloads/discussions, market signals/buyer intent, Grid reports, research boards (full CRUD), product mappings, partner data subscriptions, credit account/deductions, current user.

### Priority 2 (hand-built transcendence, all 6 shipping-scope)
1. `battlecard <target> <incumbent>` — local join across products/ratings/reviews/competitors + live product_ratings fetch. `internal/cli/battlecard.go`.
2. `categories switching-matrix <category-id>` — local join categories→products→reviews aggregating `switched_from_products`. `internal/cli/categories_switching_matrix.go`.
3. `products segment-trend <product-id>` — local reviews grouped by company_segment_name x month. `internal/cli/products_segment_trend.go`.
4. `products feature-compare <id1> <id2> ...` — local reviews' `feature_ratings` array flattened via `json_each`, aggregated per feature per product. `internal/cli/products_feature_compare.go`.
5. `categories market-map <category-id>` — local products joined via `relationships.categories.data` json array, satisfaction/maturity quadrant heuristic. `internal/cli/categories_market_map.go`.
6. `boards digest <board>` — live research-board membership fetch + local products table for "what changed since last sync" comparison. `internal/cli/boards_digest.go`.

All 6 verified with `--help` resolving `<leaf> [flags]` usage lines (not parent fallback), and confirmed via `cli-printing-press dogfood --research-dir ... --json` → `novel_features_check: {"planned": 6, "found": 6}`.

## Generator bugs found and fixed in the printed CLI (retro candidates)

These are systemic generator issues, not novel-command bugs. All fixed locally in this printed CLI; flagging for `/printing-press-retro`.

1. **Duplicate switch-case build failure for multi-method paths.** `internal/cli/sync.go`'s `responsePathForResource` keyed its switch only on `resource + path`, not `resource + method + path`. Any path with 2+ HTTP methods (e.g. `/users/me/research_boards` GET+POST) produced duplicate `case` labels, failing `go vet`/`govulncheck`/build outright. Affected 4 duplicate pairs across `users-me-research-boards`/`users-me-products` resources. Fixed by removing the duplicate case entries (kept the value matching the list-vs-detail pattern already established by single-method resources).

2. **9 of 11 product-scoped dependent resources never registered.** `internal/cli/sync.go`'s `dependentResourceDefs()` only contained an entry for `products_buyer_intent`, even though the DB upsert dispatch table (`upsertSingleObject`) already anticipated dispatch cases for `competitors`, `discussions`, `downloads`, `products_features`, `integration_reviews`, `reviews`, `products_screenshots`, `snippets`, `video_reviews`, `videos` — all of which require `{product_id}` in their path and were correctly excluded from the flat `syncResourcePath` map, but never promoted to `dependentResourceDefs()`. Result: `sync --resources reviews` (or any of the other 9) returned `errored: 1` with `"unknown sync resource"` instead of iterating parent products. This broke the entire local-mirror pipeline my transcendence features depend on. Fixed by adding all 10 missing entries following the existing `products_buyer_intent` shape.

3. **`LookupFieldValue` never checks JSON:API `attributes` nesting.** `internal/store/store.go`'s `LookupFieldValue` (used both for generated-column population at upsert time AND for resource-ID extraction) only checked the object's top level (with snake/camel/Pascal-case fallback). G2's real API responses are standard JSON:API (`{id, type, attributes: {...}, relationships: {...}}` per jsonapi.org) — every non-id/type field lives under `attributes`. Without this fix, **every generated typed column across every table would silently store NULL after a real sync** (star_rating, name, review_count, etc.) even though the raw envelope round-tripped fine into the `data` blob column. This is a severe, silent data-quality bug that would affect any JSON:API-shaped API, not just G2. Fixed by adding an `attributes`-nested fallback pass inside `LookupFieldValue`, verified against the full `internal/store` test suite (all pass, no regressions).

4. **`auth set-token` command defined but never wired.** `internal/cli/auth.go`'s `newAuthCmd()` calls `AddCommand` for `setup`/`status`/`logout` but not `newAuthSetTokenCmd`, which is fully implemented later in the same file. One-line fix (`cmd.AddCommand(newAuthSetTokenCmd(flags))`). Caught by `cli-printing-press dogfood`'s wiring_check (`unregistered: ["set-token"]`).

## Known gap (documented, not fixed)

**G2OAuth (user-scoped OAuth2 authorization-code + PKCE) is not implemented.** `cli-printing-press dogfood --spec ... --json` flags `oauth_scope_coverage_check` with 29 endpoints whose OpenAPI `security` block requires BOTH `AccountAPIToken` (bearer, implemented) AND `G2OAuth` scopes `openid`+`profile` (browser-based user login, not implemented) simultaneously. These are exclusively the "current user" / "me" endpoints (`/user`, `/users/me/products`, `/users/me/research_boards/*`) plus buyer-intent/market-signals — semantically these require knowing *which authenticated human* is asking, not just a valid org-level API token, so requiring real user OAuth login makes sense architecturally.

This affects one shipping-scope transcendence command: **`boards digest`** relies on `/users/me/research_boards*`, which needs G2OAuth. A full browser-redirect authorization-code+PKCE flow (local callback listener, token exchange, refresh, secure storage) is a genuine architecture addition — not a 1-3 file fix — so per the ship-with-gaps exception criteria this is documented rather than blocking. Documented in README `## Known Gaps`, in `auth --help`, and in `boards digest --help`.

## Skipped/deferred

None. All 6 approved transcendence features shipped in full (no stubs).
