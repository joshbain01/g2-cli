// Copyright 2026 joshbain01 and contributors. Licensed under Apache-2.0. See LICENSE.
// pp:data-source live

package cli

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"g2-pp-cli/internal/client"

	"github.com/spf13/cobra"
)

// errBoardNotMatched distinguishes "the API call succeeded but no board with
// this id/title exists" from any other failure (network, config, auth), so
// the caller doesn't mislabel e.g. a missing G2_DEFAULT_HOST as "not found".
var errBoardNotMatched = errors.New("no board matched")

type boardDigestMember struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Slug            string  `json:"slug"`
	StarRating      float64 `json:"star_rating"`
	ReviewCount     int64   `json:"review_count"`
	LastKnownRating float64 `json:"last_known_star_rating,omitempty"`
	RatingChanged   bool    `json:"rating_changed"`
	InLocalStore    bool    `json:"in_local_store"`
}

type boardDigestView struct {
	BoardID string              `json:"board_id"`
	Members []boardDigestMember `json:"members"`
	Note    string              `json:"note,omitempty"`
}

func newNovelBoardsDigestCmd(flags *rootFlags) *cobra.Command {
	var dbPath string

	cmd := &cobra.Command{
		Use:   "digest <board-uuid-or-title>",
		Short: "Get a current-state summary of every product on a saved G2 Research Board",
		Long: `Fetches the current member list of a saved G2 Research Board (live — boards
are a small, personal curation list, so a live call is cheap and current)
and, when the board's products are also in the local synced store, flags
whether the star rating changed since the last sync — turning a static G2
saved list into a "what changed since last week" tool.

Accepts either the board's UUID or its title.

Known gap: G2's spec requires G2OAuth user login (in addition to a bearer
token) for research board endpoints. This CLI implements bearer-token auth
only, so this command may 401/403 until G2OAuth support ships. See the
README's Known Gaps section.`,
		Example:     "  g2-pp-cli boards digest my-watchlist-board --json",
		Annotations: map[string]string{"mcp:read-only": "true", "pp:typed-exit-codes": "0,2,3"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 && cmd.Flags().NFlag() == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				fmt.Fprintln(cmd.OutOrStdout(), "would fetch research board digest")
				return nil
			}
			if len(args) < 1 || args[0] == "" {
				_ = cmd.Usage()
				return usageErr(fmt.Errorf("digest requires a board uuid or title argument"))
			}
			ctx, cancel := boundCtx(cmd.Context(), flags)
			defer cancel()

			c, err := flags.newClient()
			if err != nil {
				return err
			}

			boardUUID, err := resolveBoardUUID(ctx, c, args[0])
			if err != nil {
				if errors.Is(err, errBoardNotMatched) {
					notFoundErrVal := notFoundErr(fmt.Errorf("research board %q not found: %w", args[0], err))
					writeAPIErrorEnvelope(flags, notFoundErrVal, 3)
					return notFoundErrVal
				}
				// Any other failure (network, config, auth, HTTP error) is not a
				// "board not found" — classify it so a missing G2_DEFAULT_HOST or
				// bad token doesn't get mislabeled as a data-not-found result.
				classified := classifyAPIError(err, flags)
				writeAPIErrorEnvelope(flags, classified, ExitCode(classified))
				return classified
			}

			path := replacePathParam("/api/v2/users/me/research_boards/{research_board_uuid}/products", "research_board_uuid", boardUUID)
			data, err := c.Get(ctx, path, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			var envelope struct {
				Data []struct {
					ID         string `json:"id"`
					Attributes struct {
						Name        string `json:"name"`
						Slug        string `json:"slug"`
						StarRating  string `json:"star_rating"`
						ReviewCount int64  `json:"review_count"`
					} `json:"attributes"`
				} `json:"data"`
			}
			if err := json.Unmarshal(data, &envelope); err != nil {
				return fmt.Errorf("parsing board products: %w", err)
			}

			if dbPath == "" {
				dbPath = defaultDBPath("g2-pp-cli")
			}
			var localDB *sql.DB
			if db, openErr := sql.Open("sqlite", dbPath); openErr == nil {
				if pingErr := db.PingContext(ctx); pingErr == nil {
					localDB = db
					defer localDB.Close()
				} else {
					_ = db.Close()
				}
			}

			members := make([]boardDigestMember, 0, len(envelope.Data))
			for _, item := range envelope.Data {
				starRating, parseErr := strconv.ParseFloat(item.Attributes.StarRating, 64)
				if parseErr != nil {
					starRating = 0
				}
				m := boardDigestMember{
					ID:          item.ID,
					Name:        item.Attributes.Name,
					Slug:        item.Attributes.Slug,
					StarRating:  starRating,
					ReviewCount: item.Attributes.ReviewCount,
				}
				if localDB != nil {
					var lastKnown sql.NullFloat64
					row := localDB.QueryRowContext(ctx, `SELECT star_rating FROM products WHERE id = ?`, item.ID)
					if scanErr := row.Scan(&lastKnown); scanErr == nil {
						m.InLocalStore = true
						m.LastKnownRating = lastKnown.Float64
						m.RatingChanged = lastKnown.Valid && lastKnown.Float64 != starRating
					}
				}
				members = append(members, m)
			}

			view := boardDigestView{BoardID: boardUUID, Members: members}
			if localDB == nil {
				view.Note = "no local mirror found; ratings shown are live only. Run sync --resources products to enable change detection."
			}

			if flags.asJSON || (!isTerminal(cmd.OutOrStdout()) && !flags.csv && !flags.quiet && !flags.plain) {
				return printJSONFiltered(cmd.OutOrStdout(), view, flags)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Board digest: %s (%d members)\n\n", boardUUID, len(members))
			for _, m := range members {
				changeNote := ""
				if m.RatingChanged {
					changeNote = fmt.Sprintf("  (was %.2f)", m.LastKnownRating)
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%-30s %6.2f  reviews=%-6d%s\n", m.Name, m.StarRating, m.ReviewCount, changeNote)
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

// resolveBoardUUID accepts a literal board UUID or resolves a board title to
// its UUID by listing the user's research boards.
func resolveBoardUUID(ctx context.Context, c *client.Client, idOrTitle string) (string, error) {
	data, err := c.Get(ctx, "/api/v2/users/me/research_boards", nil)
	if err != nil {
		return "", err
	}
	var envelope struct {
		Data []struct {
			ID         string `json:"id"`
			Attributes struct {
				Title string `json:"title"`
			} `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return "", err
	}
	for _, board := range envelope.Data {
		if board.ID == idOrTitle {
			return board.ID, nil
		}
	}
	for _, board := range envelope.Data {
		if board.Attributes.Title == idOrTitle {
			return board.ID, nil
		}
	}
	return "", fmt.Errorf("%w: id or title %q", errBoardNotMatched, idOrTitle)
}
