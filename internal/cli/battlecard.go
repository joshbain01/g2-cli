// Copyright 2026 joshbain01 and contributors. Licensed under Apache-2.0. See LICENSE.
// pp:data-source auto

package cli

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"g2-pp-cli/internal/client"

	"github.com/spf13/cobra"
)

type battlecardProduct struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Slug        string             `json:"slug"`
	Domain      string             `json:"domain,omitempty"`
	StarRating  float64            `json:"star_rating"`
	ReviewCount int64              `json:"review_count"`
	Ratings     map[string]float64 `json:"ratings,omitempty"`
	RatingsErr  string             `json:"ratings_error,omitempty"`
}

type battlecardSegment struct {
	Segment     string  `json:"segment"`
	ReviewCount int     `json:"review_count"`
	AvgRating   float64 `json:"avg_rating"`
}

type battlecardView struct {
	Target              battlecardProduct   `json:"target"`
	Incumbent           battlecardProduct   `json:"incumbent"`
	TargetSegments      []battlecardSegment `json:"target_segment_breakdown"`
	IncumbentSegments   []battlecardSegment `json:"incumbent_segment_breakdown"`
	SwitchedToTarget    int                 `json:"reviewers_switched_to_target_from_incumbent"`
	SwitchedToIncumbent int                 `json:"reviewers_switched_to_incumbent_from_target"`
	Note                string              `json:"note,omitempty"`
}

func newNovelBattlecardCmd(flags *rootFlags) *cobra.Command {
	var dbPath string

	cmd := &cobra.Command{
		Use:   "battlecard <target> <incumbent>",
		Short: "Generate a one-shot competitive battlecard for your product idea against a named incumbent: ratings, segment breakdown",
		Long: `Generate a one-shot competitive battlecard comparing a target product idea
against a named incumbent: star ratings, the 7 satisfaction sub-scores,
segment-level (Small-Business/Mid-Market/Enterprise) satisfaction breakdown,
and how many reviewers report switching between the two products.

Reads target/incumbent products and reviews from the local synced store —
run 'g2-pp-cli sync --resources products,reviews' first. For richer
switching and segment data, sync reviews with the market_intelligence
serializer: 'g2-pp-cli sync --resources reviews --param serializer=market_intelligence'.

Use this for a single target-vs-incumbent narrative. For a category-wide
switching graph use 'categories switching-matrix' instead; for N-product
feature-level deep-dives use 'products feature-compare' instead.`,
		Example:     "  g2-pp-cli battlecard my-observability-platform solarwinds-observability-cloud --json",
		Annotations: map[string]string{"mcp:read-only": "true", "pp:typed-exit-codes": "0,2,3"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 && cmd.Flags().NFlag() == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				fmt.Fprintln(cmd.OutOrStdout(), "would generate battlecard for target vs incumbent")
				return nil
			}
			if len(args) < 2 {
				_ = cmd.Usage()
				return usageErr(fmt.Errorf("battlecard requires two arguments: <target> <incumbent> (product id or slug)"))
			}
			ctx, cancel := boundCtx(cmd.Context(), flags)
			defer cancel()

			if dbPath == "" {
				dbPath = defaultDBPath("g2-pp-cli")
			}
			if _, statErr := os.Stat(dbPath); os.IsNotExist(statErr) {
				fmt.Fprintf(cmd.ErrOrStderr(), "no local mirror at %s\nrun: g2-pp-cli sync --resources products,reviews --db %s\n", dbPath, dbPath)
				if flags.asJSON || flags.agent {
					fmt.Fprintln(cmd.OutOrStdout(), "{}")
				}
				return nil
			}

			db, err := sql.Open("sqlite", dbPath)
			if err != nil {
				return fmt.Errorf("opening database: %w", err)
			}
			defer db.Close()

			target, err := lookupBattlecardProduct(ctx, db, args[0])
			if err != nil {
				notFoundErrVal := notFoundErr(fmt.Errorf("target %q not found in local store; run sync --resources products first: %w", args[0], err))
				writeAPIErrorEnvelope(flags, notFoundErrVal, 3)
				return notFoundErrVal
			}
			incumbent, err := lookupBattlecardProduct(ctx, db, args[1])
			if err != nil {
				notFoundErrVal := notFoundErr(fmt.Errorf("incumbent %q not found in local store; run sync --resources products first: %w", args[1], err))
				writeAPIErrorEnvelope(flags, notFoundErrVal, 3)
				return notFoundErrVal
			}

			if c, clientErr := flags.newClient(); clientErr == nil {
				fetchProductRatingsLive(ctx, c, &target)
				fetchProductRatingsLive(ctx, c, &incumbent)
			}

			targetSegs, err1 := segmentBreakdown(ctx, db, target.ID)
			incumbentSegs, err2 := segmentBreakdown(ctx, db, incumbent.ID)

			switchedToTarget, err3 := countSwitchers(ctx, db, target.ID, incumbent.Name)
			switchedToIncumbent, err4 := countSwitchers(ctx, db, incumbent.ID, target.Name)

			view := battlecardView{
				Target:              target,
				Incumbent:           incumbent,
				TargetSegments:      targetSegs,
				IncumbentSegments:   incumbentSegs,
				SwitchedToTarget:    switchedToTarget,
				SwitchedToIncumbent: switchedToIncumbent,
			}
			if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
				view.Note = "some segment/switching data unavailable; sync reviews with --param serializer=market_intelligence for full coverage"
			}

			if flags.asJSON || (!isTerminal(cmd.OutOrStdout()) && !flags.csv && !flags.quiet && !flags.plain) {
				return printJSONFiltered(cmd.OutOrStdout(), view, flags)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "%s vs %s\n\n", target.Name, incumbent.Name)
			fmt.Fprintf(cmd.OutOrStdout(), "%-30s %10s %14s\n", "", target.Name, incumbent.Name)
			fmt.Fprintf(cmd.OutOrStdout(), "%-30s %10.2f %14.2f\n", "Star rating", target.StarRating, incumbent.StarRating)
			fmt.Fprintf(cmd.OutOrStdout(), "%-30s %10d %14d\n", "Review count", target.ReviewCount, incumbent.ReviewCount)
			for k := range target.Ratings {
				fmt.Fprintf(cmd.OutOrStdout(), "%-30s %10.2f %14.2f\n", k, target.Ratings[k], incumbent.Ratings[k])
			}
			fmt.Fprintf(cmd.OutOrStdout(), "\nSwitching: %d reviewers moved to %s from %s; %d moved to %s from %s\n",
				switchedToTarget, target.Name, incumbent.Name, switchedToIncumbent, incumbent.Name, target.Name)
			if view.Note != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "\nNote: %s\n", view.Note)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&dbPath, "db", "", "SQLite database file path (default: resolved data directory data.db)")
	return cmd
}

// lookupBattlecardProduct resolves a product by local id or slug match.
func lookupBattlecardProduct(ctx context.Context, db *sql.DB, idOrSlug string) (battlecardProduct, error) {
	var p battlecardProduct
	var domain sql.NullString
	var starRating sql.NullFloat64
	var reviewCount sql.NullInt64
	row := db.QueryRowContext(ctx, `SELECT id, COALESCE(name, ''), COALESCE(slug, ''), domain, star_rating, review_count
		FROM products WHERE id = ? OR slug = ? LIMIT 1`, idOrSlug, idOrSlug)
	if err := row.Scan(&p.ID, &p.Name, &p.Slug, &domain, &starRating, &reviewCount); err != nil {
		return p, err
	}
	p.Domain = domain.String
	p.StarRating = starRating.Float64
	p.ReviewCount = reviewCount.Int64
	if p.Name == "" {
		p.Name = idOrSlug
	}
	return p, nil
}

// fetchProductRatingsLive calls the live product_ratings endpoint. Best-effort:
// this resource has no local table (single-object-per-product, cheap to fetch
// live), and entitlement-gated tokens may 403 — recorded as RatingsErr rather
// than failing the whole battlecard.
func fetchProductRatingsLive(ctx context.Context, c *client.Client, p *battlecardProduct) {
	data, err := c.Get(ctx, replacePathParam("/api/v2/product_ratings/{product_id}", "product_id", p.ID), nil)
	if err != nil {
		p.RatingsErr = err.Error()
		return
	}
	var envelope struct {
		Data struct {
			Attributes map[string]float64 `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		p.RatingsErr = err.Error()
		return
	}
	p.Ratings = envelope.Data.Attributes
}

func segmentBreakdown(ctx context.Context, db *sql.DB, productID string) ([]battlecardSegment, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT
			COALESCE(json_extract(data, '$.attributes.company_segment_name'), 'unknown') AS segment,
			COUNT(*) AS n,
			AVG(COALESCE(json_extract(data, '$.attributes.star_rating'), json_extract(data, '$.attributes.rating'))) AS avg_rating
		FROM reviews
		WHERE products_id = ? AND json_valid(data)
		GROUP BY segment
		ORDER BY n DESC`, productID)
	if err != nil {
		return nil, err
	}
	raw := make([]battlecardSegment, 0)
	for rows.Next() {
		var seg battlecardSegment
		var avg sql.NullFloat64
		if scanErr := rows.Scan(&seg.Segment, &seg.ReviewCount, &avg); scanErr != nil {
			_ = rows.Close()
			return nil, scanErr
		}
		seg.AvgRating = avg.Float64
		raw = append(raw, seg)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	return raw, nil
}

// countSwitchers counts local reviews of toProductID whose switched_from_products
// field (market_intelligence serializer only) mentions fromProductName.
func countSwitchers(ctx context.Context, db *sql.DB, toProductID, fromProductName string) (int, error) {
	if strings.TrimSpace(fromProductName) == "" {
		return 0, nil
	}
	var count int
	row := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM reviews
		WHERE products_id = ?
		  AND json_valid(data)
		  AND json_extract(data, '$.attributes.switched_from_products') IS NOT NULL
		  AND LOWER(json_extract(data, '$.attributes.switched_from_products')) LIKE '%' || LOWER(?) || '%'`,
		toProductID, fromProductName)
	if err := row.Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}
