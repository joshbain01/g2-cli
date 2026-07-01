# G2 CLI Polish Report

## Before/After

| Metric | Before | After |
|---|---|---|
| Scorecard (no live-check) | 95/100 | 95/100 |
| Scorecard (with live-check penalty) | 94/100 | 94/100 |
| Verify | 100% | 100% |
| go vet | 0 | 0 |
| gosec (hand-authored, unresolved) | 1 | 0 |
| Tools-audit | 0 pending | 0 pending |

## Fix applied

- `internal/cli/boards_digest.go`: replaced unchecked `fmt.Sscanf(item.Attributes.StarRating, "%f", &starRating)` (gosec G104, hand-authored) with `strconv.ParseFloat` plus explicit error handling — a malformed `star_rating` string now falls back to 0 instead of silently discarding a parse error.

## Skipped findings (generator-emitted code, retro candidates or verified false positives)

- gosec G304 x7 (config.go, paths.go x2, credentials.go, client.go, import.go x2, cache.go) — standard CLI own-file-path reads.
- gosec G104 x20 remaining (generated store.go/paths.go/client.go).
- gosec G201 x2 (generated store.go) — verified false positive: field is validated against `validIdentifierRE` before interpolation.
- gosec G117 (generated credentials.go) — false positive: `AccessToken` is a legitimate field name.
- gosec G119 (generated client.go) — verified false positive: auth-header redirect logic is same-host gated.
- gosec G204 (generated cobratree/shellout.go) — by design, Cloudflare-pattern code-orchestration executor.
- Live-check 6/6 sample failures — no G2 credentials in this environment (expected, matches prior shipcheck documentation).
- cache_freshness 5/10 — generated-code gap ("cache freshness helper not emitted"), retro candidate.
- mcp_quality 8/10 — mechanical audit clean; hand-written novel commands already agent-grade.

## Verdict

`ship_recommendation: ship`, `further_polish_recommended: no` — remaining item (live matrix) requires real G2 credentials unavailable this session, already documented via `phase5-skip.json`.
