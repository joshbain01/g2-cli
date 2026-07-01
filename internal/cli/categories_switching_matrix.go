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

type switchingEdge struct {
	FromProduct string `json:"from_product"`
	ToProduct   string `json:"to_product"`
	Reviewers   int    `json:"reviewers"`
}

type switchingMatrixView struct {
	CategoryID string          `json:"category_id"`
	Products   int             `json:"products_in_category"`
	Edges      []switchingEdge `json:"switching_edges"`
	Note       string          `json:"note,omitempty"`
}

func newNovelCategoriesSwitchingMatrixCmd(flags *rootFlags) *cobra.Command {
	var dbPath string
	var minReviewers int

	cmd := &cobra.Command{
		Use:   "switching-matrix <category-id>",
		Short: "Build a category-wide graph of which vendors are losing customers to which other vendors",
		Long: `Aggregates the switched_from_products field across every review of every
product in a category into a many-to-many win/loss graph — no single G2
endpoint computes this.

Reads categories, products, and reviews from the local synced store — run
'g2-pp-cli sync --resources categories,products,reviews' first, and for
switching data sync reviews with the market_intelligence serializer:
'g2-pp-cli sync --resources reviews --param serializer=market_intelligence'.

Use this for a whole-category graph of who's losing share to whom. For a
single named pair (my product vs one incumbent) use 'battlecard' instead —
it is faster and more readable for two products.`,
		Example:     "  g2-pp-cli categories switching-matrix it-infrastructure-monitoring --json",
		Annotations: map[string]string{"mcp:read-only": "true", "pp:typed-exit-codes": "0,2,3"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 && cmd.Flags().NFlag() == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				fmt.Fprintln(cmd.OutOrStdout(), "would build switching matrix for category")
				return nil
			}
			if len(args) < 1 || args[0] == "" {
				_ = cmd.Usage()
				return usageErr(fmt.Errorf("switching-matrix requires a category id argument"))
			}
			ctx, cancel := boundCtx(cmd.Context(), flags)
			defer cancel()

			if dbPath == "" {
				dbPath = defaultDBPath("g2-pp-cli")
			}
			if _, statErr := os.Stat(dbPath); os.IsNotExist(statErr) {
				fmt.Fprintf(cmd.ErrOrStderr(), "no local mirror at %s\nrun: g2-pp-cli sync --resources categories,products,reviews --db %s\n", dbPath, dbPath)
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
			products, err := productsInCategory(ctx, db, categoryID)
			if err != nil {
				return fmt.Errorf("querying products in category: %w", err)
			}
			if len(products) == 0 {
				view := switchingMatrixView{CategoryID: categoryID, Products: 0, Edges: []switchingEdge{}, Note: "no products found for this category id in the local store; sync products and categories first"}
				return printJSONFiltered(cmd.OutOrStdout(), view, flags)
			}

			nameByID := make(map[string]string, len(products))
			for _, p := range products {
				nameByID[p.ID] = p.Name
			}

			edgeCounts := map[[2]string]int{}
			for _, p := range products {
				switches, swErr := switchesInto(ctx, db, p.ID)
				if swErr != nil {
					continue
				}
				for fromName, count := range switches {
					fromID := ""
					for id, name := range nameByID {
						if strings.EqualFold(name, fromName) {
							fromID = id
							break
						}
					}
					if fromID == "" || fromID == p.ID {
						continue
					}
					edgeCounts[[2]string{fromID, p.ID}] += count
				}
			}

			edges := make([]switchingEdge, 0, len(edgeCounts))
			for pair, count := range edgeCounts {
				if count < minReviewers {
					continue
				}
				edges = append(edges, switchingEdge{
					FromProduct: nameByID[pair[0]],
					ToProduct:   nameByID[pair[1]],
					Reviewers:   count,
				})
			}
			sort.Slice(edges, func(i, j int) bool { return edges[i].Reviewers > edges[j].Reviewers })

			view := switchingMatrixView{CategoryID: categoryID, Products: len(products), Edges: edges}
			if len(edges) == 0 {
				view.Note = "no switching data found; sync reviews with --param serializer=market_intelligence for switched_from_products coverage"
			}

			if flags.asJSON || (!isTerminal(cmd.OutOrStdout()) && !flags.csv && !flags.quiet && !flags.plain) {
				return printJSONFiltered(cmd.OutOrStdout(), view, flags)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Switching matrix for category %s (%d products)\n\n", categoryID, len(products))
			for _, e := range edges {
				fmt.Fprintf(cmd.OutOrStdout(), "%s -> %s: %d reviewers\n", e.FromProduct, e.ToProduct, e.Reviewers)
			}
			if view.Note != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "\nNote: %s\n", view.Note)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&dbPath, "db", "", "SQLite database file path (default: resolved data directory data.db)")
	cmd.Flags().IntVar(&minReviewers, "min-reviewers", 1, "minimum reviewer count for an edge to be included")
	return cmd
}

type switchingMatrixProduct struct {
	ID   string
	Name string
}

// productsInCategory finds every locally synced product whose JSON:API
// relationships.categories.data array contains categoryID.
func productsInCategory(ctx context.Context, db *sql.DB, categoryID string) ([]switchingMatrixProduct, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT DISTINCT p.id, COALESCE(p.name, '')
		FROM products p, json_each(json_extract(p.data, '$.relationships.categories.data')) je
		WHERE json_valid(p.data) AND json_extract(je.value, '$.id') = ?`, categoryID)
	if err != nil {
		return nil, err
	}
	out := make([]switchingMatrixProduct, 0)
	for rows.Next() {
		var p switchingMatrixProduct
		if scanErr := rows.Scan(&p.ID, &p.Name); scanErr != nil {
			_ = rows.Close()
			return nil, scanErr
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	return out, nil
}

// switchesInto returns, for reviews of productID, a map of the product name
// reviewers say they switched FROM, to the count of reviewers who said so.
//
// switched_from_products is a JSON array of product name strings; elements
// are extracted via json_each rather than manual bracket-trim/comma-split so
// that names containing a literal comma (e.g. "Salesforce, Inc.") survive
// intact.
func switchesInto(ctx context.Context, db *sql.DB, productID string) (map[string]int, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT je.value
		FROM reviews r, json_each(json_extract(r.data, '$.attributes.switched_from_products')) je
		WHERE r.products_id = ? AND json_valid(r.data)`, productID)
	if err != nil {
		return nil, err
	}
	raw := make([]string, 0)
	for rows.Next() {
		var s sql.NullString
		if scanErr := rows.Scan(&s); scanErr != nil {
			_ = rows.Close()
			return nil, scanErr
		}
		if s.Valid && strings.TrimSpace(s.String) != "" {
			raw = append(raw, strings.TrimSpace(s.String))
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	counts := map[string]int{}
	for _, name := range raw {
		counts[name]++
	}
	return counts, nil
}
