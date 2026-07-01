// Copyright 2026 joshbain01 and contributors. Licensed under Apache-2.0. See LICENSE.
// pp:data-source local

package cli

import (
	"database/sql"
	"fmt"
	"os"
	"sort"

	"github.com/spf13/cobra"
)

type marketMapEntry struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Slug             string  `json:"slug"`
	StarRating       float64 `json:"star_rating"`
	ReviewCount      int64   `json:"review_count"`
	MaturityQuadrant string  `json:"maturity_quadrant"`
}

type marketMapView struct {
	CategoryID string           `json:"category_id"`
	Vendors    []marketMapEntry `json:"vendors"`
	Note       string           `json:"note,omitempty"`
}

func newNovelCategoriesMarketMapCmd(flags *rootFlags) *cobra.Command {
	var dbPath string

	cmd := &cobra.Command{
		Use:   "market-map <category-id>",
		Short: "Plot every vendor in a category by satisfaction vs review-count maturity to build a self-derived market landscape.",
		Long: `Joins categories, products, and locally-synced star ratings/review counts
into a self-derived satisfaction-vs-market-presence positioning table — a
market landscape view for category-entry scoping.

Reads categories and products from the local synced store — run
'g2-pp-cli sync --resources categories,products' first.

This is a locally-computed positioning proxy (satisfaction vs review-count
maturity), NOT G2's official paid Grid® quadrant. For official Grid
quadrant scores (entitlement-gated) use 'reports <product_id>' instead.`,
		Example:     "  g2-pp-cli categories market-map it-infrastructure-monitoring --json",
		Annotations: map[string]string{"mcp:read-only": "true", "pp:typed-exit-codes": "0,2,3"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 && cmd.Flags().NFlag() == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				fmt.Fprintln(cmd.OutOrStdout(), "would build market map for category")
				return nil
			}
			if len(args) < 1 || args[0] == "" {
				_ = cmd.Usage()
				return usageErr(fmt.Errorf("market-map requires a category id argument"))
			}
			ctx, cancel := boundCtx(cmd.Context(), flags)
			defer cancel()

			if dbPath == "" {
				dbPath = defaultDBPath("g2-pp-cli")
			}
			if _, statErr := os.Stat(dbPath); os.IsNotExist(statErr) {
				fmt.Fprintf(cmd.ErrOrStderr(), "no local mirror at %s\nrun: g2-pp-cli sync --resources categories,products --db %s\n", dbPath, dbPath)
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

			categoryID := args[0]
			rows, err := db.QueryContext(ctx, `
				SELECT DISTINCT p.id, COALESCE(p.name, ''), COALESCE(p.slug, ''), COALESCE(p.star_rating, 0), COALESCE(p.review_count, 0)
				FROM products p, json_each(json_extract(p.data, '$.relationships.categories.data')) je
				WHERE json_valid(p.data) AND json_extract(je.value, '$.id') = ?`, categoryID)
			if err != nil {
				return fmt.Errorf("query: %w", err)
			}
			vendors := make([]marketMapEntry, 0)
			var maxReviews int64
			for rows.Next() {
				var v marketMapEntry
				if scanErr := rows.Scan(&v.ID, &v.Name, &v.Slug, &v.StarRating, &v.ReviewCount); scanErr != nil {
					_ = rows.Close()
					return fmt.Errorf("scan: %w", scanErr)
				}
				vendors = append(vendors, v)
				if v.ReviewCount > maxReviews {
					maxReviews = v.ReviewCount
				}
			}
			if err := rows.Err(); err != nil {
				_ = rows.Close()
				return fmt.Errorf("iterate: %w", err)
			}
			if err := rows.Close(); err != nil {
				return fmt.Errorf("close: %w", err)
			}

			// Maturity quadrant: high satisfaction (>=4.0) / high presence
			// (review count >= half the category's max) crossed into four
			// labeled buckets. This is a local heuristic, not G2's Grid math.
			for i := range vendors {
				highSat := vendors[i].StarRating >= 4.0
				highPresence := maxReviews > 0 && vendors[i].ReviewCount*2 >= maxReviews
				switch {
				case highSat && highPresence:
					vendors[i].MaturityQuadrant = "leader"
				case highSat && !highPresence:
					vendors[i].MaturityQuadrant = "high_performer"
				case !highSat && highPresence:
					vendors[i].MaturityQuadrant = "contender"
				default:
					vendors[i].MaturityQuadrant = "niche"
				}
			}
			sort.Slice(vendors, func(i, j int) bool {
				if vendors[i].StarRating != vendors[j].StarRating {
					return vendors[i].StarRating > vendors[j].StarRating
				}
				return vendors[i].ReviewCount > vendors[j].ReviewCount
			})

			view := marketMapView{CategoryID: categoryID, Vendors: vendors}
			if len(vendors) == 0 {
				view.Note = "no products found for this category id in the local store; sync categories and products first"
			}

			if flags.asJSON || (!isTerminal(cmd.OutOrStdout()) && !flags.csv && !flags.quiet && !flags.plain) {
				return printJSONFiltered(cmd.OutOrStdout(), view, flags)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Market map for category %s (%d vendors)\n\n", categoryID, len(vendors))
			for _, v := range vendors {
				fmt.Fprintf(cmd.OutOrStdout(), "%-30s %6.2f  reviews=%-6d  %s\n", v.Name, v.StarRating, v.ReviewCount, v.MaturityQuadrant)
			}
			if view.Note != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "\nNote: %s\n", view.Note)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&dbPath, "db", "", "SQLite database file path (default: resolved data directory data.db)")
	return cmd
}
