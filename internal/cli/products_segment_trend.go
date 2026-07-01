// Copyright 2026 joshbain01 and contributors. Licensed under Apache-2.0. See LICENSE.
// pp:data-source local

package cli

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

type segmentTrendPoint struct {
	Month       string  `json:"month"`
	Segment     string  `json:"segment"`
	ReviewCount int     `json:"review_count"`
	AvgRating   float64 `json:"avg_rating"`
}

type segmentTrendView struct {
	ProductID string              `json:"product_id"`
	Segment   string              `json:"segment,omitempty"`
	Trend     []segmentTrendPoint `json:"trend"`
	Note      string              `json:"note,omitempty"`
}

func newNovelProductsSegmentTrendCmd(flags *rootFlags) *cobra.Command {
	var flagSegment string
	var dbPath string

	cmd := &cobra.Command{
		Use:   "segment-trend <product-id>",
		Short: "Track a product's satisfaction trend broken out by company size segment (Small-Business, Mid-Market, Enterprise)",
		Long: `Aggregates locally-synced reviews by company size segment (Small-Business,
Mid-Market, Enterprise) and by the month each review was published, showing
whether satisfaction is trending up or down per segment — a signal the
product's single aggregate star rating hides.

Reads reviews from the local synced store — run 'g2-pp-cli sync --resources
products,reviews' first. Segment data requires the market_intelligence
serializer: 'g2-pp-cli sync --resources reviews --param serializer=market_intelligence'.

Use for per-segment trend of a single product. For the product's overall
7-sub-score snapshot (unsegmented), use 'product-ratings <product_id>' instead.`,
		Example:     "  g2-pp-cli products segment-trend solarwinds-observability-cloud --segment enterprise --json",
		Annotations: map[string]string{"mcp:read-only": "true", "pp:typed-exit-codes": "0,2,3"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 && cmd.Flags().NFlag() == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				fmt.Fprintln(cmd.OutOrStdout(), "would compute segment satisfaction trend")
				return nil
			}
			if len(args) < 1 || args[0] == "" {
				_ = cmd.Usage()
				return usageErr(fmt.Errorf("segment-trend requires a product id or slug argument"))
			}
			ctx, cancel := boundCtx(cmd.Context(), flags)
			defer cancel()

			if dbPath == "" {
				dbPath = defaultDBPath("g2-pp-cli")
			}
			if _, statErr := os.Stat(dbPath); os.IsNotExist(statErr) {
				fmt.Fprintf(cmd.ErrOrStderr(), "no local mirror at %s\nrun: g2-pp-cli sync --resources products,reviews --db %s\n", dbPath, dbPath)
				if flags.asJSON || flags.agent {
					fmt.Fprintln(cmd.OutOrStdout(), "[]")
				}
				return nil
			}

			db, err := sql.Open("sqlite", dbPath)
			if err != nil {
				return fmt.Errorf("opening database: %w", err)
			}
			defer db.Close()

			productID, err := resolveProductID(ctx, db, args[0])
			if err != nil {
				notFoundErrVal := notFoundErr(fmt.Errorf("product %q not found in local store; run sync --resources products first: %w", args[0], err))
				writeAPIErrorEnvelope(flags, notFoundErrVal, 3)
				return notFoundErrVal
			}

			query := `
				SELECT
					substr(COALESCE(json_extract(data, '$.attributes.published_at'), json_extract(data, '$.attributes.submitted_at')), 1, 7) AS month,
					COALESCE(json_extract(data, '$.attributes.company_segment_name'), 'unknown') AS segment,
					COUNT(*) AS n,
					AVG(COALESCE(json_extract(data, '$.attributes.star_rating'), json_extract(data, '$.attributes.rating'))) AS avg_rating
				FROM reviews
				WHERE products_id = ? AND month IS NOT NULL`
			queryArgs := []any{productID}
			if strings.TrimSpace(flagSegment) != "" {
				query += ` AND LOWER(segment) = LOWER(?)`
				queryArgs = append(queryArgs, flagSegment)
			}
			query += ` GROUP BY month, segment ORDER BY month ASC, segment ASC`

			rows, err := db.QueryContext(ctx, query, queryArgs...)
			if err != nil {
				return fmt.Errorf("query: %w", err)
			}
			points := make([]segmentTrendPoint, 0)
			for rows.Next() {
				var p segmentTrendPoint
				var avg sql.NullFloat64
				if scanErr := rows.Scan(&p.Month, &p.Segment, &p.ReviewCount, &avg); scanErr != nil {
					_ = rows.Close()
					return fmt.Errorf("scan: %w", scanErr)
				}
				p.AvgRating = avg.Float64
				points = append(points, p)
			}
			if err := rows.Err(); err != nil {
				_ = rows.Close()
				return fmt.Errorf("iterate: %w", err)
			}
			if err := rows.Close(); err != nil {
				return fmt.Errorf("close: %w", err)
			}
			sort.Slice(points, func(i, j int) bool {
				if points[i].Month != points[j].Month {
					return points[i].Month < points[j].Month
				}
				return points[i].Segment < points[j].Segment
			})

			view := segmentTrendView{ProductID: productID, Segment: flagSegment, Trend: points}
			if len(points) == 0 {
				view.Note = "no segmented review data found; sync reviews with --param serializer=market_intelligence for company_segment_name coverage"
			}

			if flags.asJSON || (!isTerminal(cmd.OutOrStdout()) && !flags.csv && !flags.quiet && !flags.plain) {
				return printJSONFiltered(cmd.OutOrStdout(), view, flags)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Segment trend for %s\n\n", productID)
			for _, p := range points {
				fmt.Fprintf(cmd.OutOrStdout(), "%s  %-15s  n=%-4d  avg=%.2f\n", p.Month, p.Segment, p.ReviewCount, p.AvgRating)
			}
			if view.Note != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "\nNote: %s\n", view.Note)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&flagSegment, "segment", "", "Filter to one segment: small-business, mid-market, or enterprise")
	cmd.Flags().StringVar(&dbPath, "db", "", "SQLite database file path (default: resolved data directory data.db)")
	return cmd
}

// resolveProductID resolves a product id-or-slug argument to its local products.id.
func resolveProductID(ctx context.Context, db *sql.DB, idOrSlug string) (string, error) {
	var id string
	row := db.QueryRowContext(ctx, `SELECT id FROM products WHERE id = ? OR slug = ? LIMIT 1`, idOrSlug, idOrSlug)
	if err := row.Scan(&id); err != nil {
		return "", err
	}
	return id, nil
}
