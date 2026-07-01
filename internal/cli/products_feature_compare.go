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

type featureCompareRow struct {
	Feature string             `json:"feature"`
	Ratings map[string]float64 `json:"ratings"`
}

type featureCompareView struct {
	Products []string            `json:"products"`
	Features []featureCompareRow `json:"features"`
	Note     string              `json:"note,omitempty"`
}

func newNovelProductsFeatureCompareCmd(flags *rootFlags) *cobra.Command {
	var dbPath string

	cmd := &cobra.Command{
		Use:   "feature-compare <product-id> <product-id> [product-id...]",
		Short: "Compare feature-level satisfaction ratings across two or more named products in one heatmap.",
		Long: `Extracts and aggregates the nested feature_ratings field from the
market_intelligence review serializer across N products into a per-feature
comparison table — no endpoint pre-aggregates this across products.

Reads reviews from the local synced store — run 'g2-pp-cli sync --resources
products,reviews --param serializer=market_intelligence' first (feature
ratings only appear under the market_intelligence serializer).

Use for a deep feature-by-feature comparison across two or more named
products. For a full narrative comparison of one target vs one incumbent,
use 'battlecard' instead.`,
		Example:     "  g2-pp-cli products feature-compare my-observability-platform solarwinds-observability-cloud datadog --json",
		Annotations: map[string]string{"mcp:read-only": "true", "pp:typed-exit-codes": "0,2,3"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 && cmd.Flags().NFlag() == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				fmt.Fprintln(cmd.OutOrStdout(), "would compare feature ratings across products")
				return nil
			}
			if len(args) < 2 {
				_ = cmd.Usage()
				return usageErr(fmt.Errorf("feature-compare requires at least two product id/slug arguments"))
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

			productNames := make([]string, 0, len(args))
			productIDs := make([]string, 0, len(args))
			featureRatings := map[string]map[string]float64{} // feature -> productName -> avg rating

			for _, arg := range args {
				var name string
				var id string
				row := db.QueryRowContext(ctx, `SELECT id, COALESCE(name, ?) FROM products WHERE id = ? OR slug = ? LIMIT 1`, arg, arg, arg)
				if scanErr := row.Scan(&id, &name); scanErr != nil {
					notFoundErrVal := notFoundErr(fmt.Errorf("product %q not found in local store; run sync --resources products first: %w", arg, scanErr))
					writeAPIErrorEnvelope(flags, notFoundErrVal, 3)
					return notFoundErrVal
				}
				productNames = append(productNames, name)
				productIDs = append(productIDs, id)

				rows, qerr := db.QueryContext(ctx, `
					SELECT
						json_extract(je.value, '$.question_title') AS feature,
						AVG(json_extract(je.value, '$.answer_value')) AS avg_rating
					FROM reviews r, json_each(json_extract(r.data, '$.attributes.feature_ratings')) je
					WHERE r.products_id = ?
					  AND json_valid(r.data)
					  AND json_extract(je.value, '$.question_title') IS NOT NULL
					GROUP BY feature`, id)
				if qerr != nil {
					continue
				}
				for rows.Next() {
					var feature string
					var avg sql.NullFloat64
					if scanErr := rows.Scan(&feature, &avg); scanErr != nil {
						break
					}
					if _, ok := featureRatings[feature]; !ok {
						featureRatings[feature] = map[string]float64{}
					}
					featureRatings[feature][name] = avg.Float64
				}
				iterErr := rows.Err()
				_ = rows.Close()
				if iterErr != nil {
					continue
				}
			}

			features := make([]featureCompareRow, 0, len(featureRatings))
			for feature, byProduct := range featureRatings {
				features = append(features, featureCompareRow{Feature: feature, Ratings: byProduct})
			}
			sort.Slice(features, func(i, j int) bool { return features[i].Feature < features[j].Feature })

			view := featureCompareView{Products: productNames, Features: features}
			if len(features) == 0 {
				view.Note = "no feature-rating data found; sync reviews with --param serializer=market_intelligence for feature_ratings coverage"
			}

			if flags.asJSON || (!isTerminal(cmd.OutOrStdout()) && !flags.csv && !flags.quiet && !flags.plain) {
				return printJSONFiltered(cmd.OutOrStdout(), view, flags)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Feature comparison: %v\n\n", productNames)
			for _, f := range features {
				fmt.Fprintf(cmd.OutOrStdout(), "%-30s", f.Feature)
				for _, p := range productNames {
					fmt.Fprintf(cmd.OutOrStdout(), " %10.2f", f.Ratings[p])
				}
				fmt.Fprintln(cmd.OutOrStdout())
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
