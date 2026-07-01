# G2 CLI Shipcheck Report

## Command run

```
cli-printing-press shipcheck --dir <CLI_WORK_DIR> --spec <g2-v2-spec.yaml> --research-dir <API_RUN_DIR>
```

## Shipcheck Summary

| LEG               | RESULT | EXIT |
|-------------------|--------|------|
| verify            | PASS   | 0    |
| validate-narrative| PASS   | 0    |
| dogfood           | PASS   | 0    |
| workflow-verify   | PASS   | 0    |
| apify-audit       | PASS   | 0    |
| verify-skill      | PASS   | 0    |
| scorecard         | PASS   | 0    |

**Verdict: PASS (7/7 legs)**

## Scores

- verify pass rate: 100% (28/28, 0 critical)
- scorecard: **94/100 - Grade A**
- Novel Features: 6/6 survived
- Path Validity: 2/2 valid
- Dead Flags: 0
- Dead Functions: 0
- MCP surface: PASS (mirrors Cobra tree at runtime, Cloudflare pattern auto-applied at 52 endpoints > 50 threshold: `orchestration: code`, `endpoint_tools: hidden`, transport preserved as `[stdio, http]`)

## Top blockers found and fixed

1. **Duplicate switch-case build failure** (`internal/cli/sync.go` `responsePathForResource`) — generation failed at the `govulncheck` gate outright. Fixed by removing 4 duplicate case pairs for multi-HTTP-method paths.
2. **9/11 product-scoped dependent resources never registered** (`internal/cli/sync.go` `dependentResourceDefs()`) — `sync --resources reviews` (and 8 siblings) returned `"unknown sync resource"` errors instead of iterating parent products, breaking the entire local-mirror pipeline the transcendence features depend on. Fixed by adding all 10 missing entries.
3. **`LookupFieldValue` never checked JSON:API `attributes` nesting** (`internal/store/store.go`) — every generated typed column (star_rating, name, review_count, etc.) would silently store NULL after a real sync against this JSON:API-shaped API. Fixed with an `attributes`-fallback pass; verified against full `internal/store` test suite.
4. **`auth set-token` defined but never wired** (`internal/cli/auth.go`) — caught by dogfood's `wiring_check`. One-line `AddCommand` fix.
5. **Narrative quickstart used a nonexistent `products search` command** — fixed to the real `products get --filter-query` command in both `research.json` and the rendered README.

Full detail in the Phase 3 build log (`2026-07-01-fix-g2-pp-cli-build-log.md`), including retro-candidate write-ups for #1–4 (systemic generator bugs, not novel-command bugs).

## Polish applied post-shipcheck-pass

- All 5 "product/board not found" error paths across the 4 hand-written data-dependent transcendence commands now emit a JSON error envelope (`{"error":..., "code":3}`) via `writeAPIErrorEnvelope` when `--json` is set, matching the generated-command convention, instead of a stderr-only message. Verified with `go vet`/`go test ./...` (all pass) and a manual invocation.

## Behavioral verification (no live API key this session)

Sampled every transcendence command manually against the empty local store:
- `battlecard <unsynced-id> <unsynced-id> --json` → clean JSON error envelope, exit 3, actionable message ("run sync --resources products first").
- `categories market-map <category> --json` → clean empty-result JSON with `note` explaining no local data and the sync command to run.
- Same honest-empty pattern confirmed across all 6 commands via source review (each checks `os.Stat(dbPath)` for "no local mirror" and returns an empty/typed JSON body plus a `note` field rather than crashing or fabricating data).

Scorecard's automated "Sample Output Probe" reported 1/6 pass because it string-matches the query term in the raw output — since there is no local mirror or API key this session, all data-dependent commands correctly return empty/error responses that don't happen to echo the query term. This is the expected, correct behavior for an unsynced database, not a functional defect. Live behavioral verification against a real token is deferred to Phase 5 (skipped — no API key, see phase5-skip.json).

## Known gaps (documented, not blocking)

**G2OAuth (user-scoped OAuth2 authorization-code + PKCE) is not implemented.** 29 endpoints in the official spec (all "current user"/`me` endpoints plus buyer-intent/market-signals) require it in addition to the implemented bearer-token auth. Affects one shipping-scope transcendence command (`boards digest`). A full browser-redirect OAuth2 flow is a genuine architecture addition, not a 1-3 file fix — meets the `ship-with-gaps` exception criteria. Documented in README `## Known Gaps`, `auth --help` context, and `boards digest --help`.

## Before/after

- Before fixes: generation failed outright at `govulncheck` (duplicate switch cases); even after that, `sync --resources reviews` (and 8 siblings) failed with "unknown sync resource"; all generated typed columns would have been NULL after any real sync; `auth set-token` was unreachable.
- After fixes: clean build, `govulncheck` passes (no vulnerabilities), full `go test ./...` passes, `sync` correctly iterates dependent per-product resources, typed columns populate correctly from real JSON:API responses (verified via store test suite), `auth set-token` resolves, shipcheck umbrella 7/7 PASS, scorecard 94/100 Grade A.

## Additional fixes from Phase 4.8/4.85/4.9/4.95 review gates

- **Phase 4.8 (agentic SKILL review):** SKILL.md never disclosed the G2OAuth gap for `boards digest` — fixed by baking the disclosure into `research.json`'s `description` field (source of truth) so it survives dogfood resyncs, not just a hand-edit of the rendered file.
- **Phase 4.85 (output review):** `boards digest` mislabeled a config error (missing `G2_DEFAULT_HOST`) as "research board not found" — fixed by distinguishing a `errBoardNotMatched` sentinel from any other failure and routing the latter through `classifyAPIError`.
- **Phase 4.9 (README/SKILL/AGENTS audit):** found and fixed 3 invented command names baked into hand-written Long help text and `which.go`'s generated index (`whoami` → `user`, `products grid-report` → `reports <product_id>`, `products ratings` → `product-ratings <product_id>`), a real broken Quick Start example (`sync --resources ...,product_ratings` — not a valid syncable resource, it's a live-only single-object command), an env-var typo (`G2_DEFAULTHOST` → `G2_DEFAULT_HOST`) in 2 README locations, missing G2OAuth disclosure near `buyer-intent`/`market-signals` command docs, and an undocumented exit code 6.
- **Phase 4.95 (local code review):** fixed a comma-in-product-name parsing bug in `switchesInto` (switched from manual bracket-trim/comma-split to `json_each`), fixed a silent-error-swallow in `feature-compare`'s scan-error path, and hardened 5 SQL queries across 4 files with `json_valid()` guards so a single malformed `data` blob can't abort an entire report (previously: any one malformed review/product JSON row would kill the whole `battlecard`/`market-map`/`switching-matrix`/`feature-compare` query instead of being skipped).

All fixes verified with `go build`, `go vet`, `go test ./...` (all green), and a final `shipcheck` re-run confirming 7/7 legs still PASS after every fix round.

## Final ship recommendation: **ship**

All ship-threshold conditions met: shipcheck umbrella PASS 7/7, verify 100%, dogfood clean (oauth_scope_coverage is informational within the dogfood leg, not a blocking exit), verify-skill exits 0, scorecard 94 (well above 65), no known functional bugs in shipping-scope features beyond the honestly-documented G2OAuth gap which meets the ship-with-gaps exception criteria (architecture-scale fix, clearly documented in README + affected command help).
