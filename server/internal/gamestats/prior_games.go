package gamestats

// prior_games.go — the game history a few cards read (S7-30, #6479,
// owner answer Q14 (a)): Gus's "each Magic game you have lost to one of
// your opponents since you last won a game against them".
//
// The lobby asks once, as a table starts, about the people seated at it,
// and stamps the engine's seats with the answer (game.SetPriorGames). It
// reads only games those people played TOGETHER, and only who won them:
// a result every one of them saw at that table. Nothing is written.
//
// A game is a finished table with a result (seat_stats), or, for a
// best-of-three, each game of it (match_games, ADR 0222 §3), in the
// order they ended. A bot or an agent seat is nobody's; a draw is nobody's
// win.

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
)

// PriorGame is one finished game, as the history fold reads it: when it
// ended (Unix milliseconds; match games share their table's), the user
// IDs at it, and the winner's user ID ("" for a draw, or a winner who was
// a bot, an agent or a guest).
type PriorGame struct {
	At     int64
	No     int // the game's number within its table, 0 for a best-of-one
	Users  []string
	Winner string
}

// LostToSinceLastWin folds games, in any order, into: for each user in
// `users`, for each other user in `users`, how many games the first lost
// to the second since they last won a game against them. "Lost to" is a
// game both played that the second won; "won against" is one both played
// that the first won. Only counts of one or more are returned.
func LostToSinceLastWin(games []PriorGame, users []string) map[string]map[string]int {
	in := make(map[string]bool, len(users))
	for _, u := range users {
		if u != "" {
			in[u] = true
		}
	}
	sorted := append([]PriorGame(nil), games...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].At != sorted[j].At {
			return sorted[i].At < sorted[j].At
		}
		return sorted[i].No < sorted[j].No
	})
	out := map[string]map[string]int{}
	for _, pg := range sorted {
		w := pg.Winner
		if w == "" || !in[w] {
			continue
		}
		at := map[string]bool{}
		for _, u := range pg.Users {
			at[u] = true
		}
		if !at[w] {
			continue
		}
		for u := range at {
			if u == w || !in[u] {
				continue
			}
			// u lost to w: one more.
			if out[u] == nil {
				out[u] = map[string]int{}
			}
			out[u][w]++
			// w won against u: w's count against u starts again.
			if out[w] != nil {
				delete(out[w], u)
			}
		}
	}
	for u, m := range out {
		if len(m) == 0 {
			delete(out, u)
		}
	}
	return out
}

// PriorGamesReader reads the finished games two or more of `users`
// played together. SQLStore implements it; a server with no database has
// no history.
type PriorGamesReader interface {
	PriorGames(ctx context.Context, users []string) ([]PriorGame, error)
}

// PriorGames implements PriorGamesReader: every finished table at which
// at least two of `users` held a person's seat, as one game per table, or
// one per game of a best-of-three.
func (s *SQLStore) PriorGames(ctx context.Context, users []string) ([]PriorGame, error) {
	var ids []any
	seen := map[string]bool{}
	for _, u := range users {
		if u != "" && !seen[u] {
			seen[u] = true
			ids = append(ids, u)
		}
	}
	if len(ids) < 2 {
		return nil, nil
	}
	marks := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := append(append([]any(nil), ids...), ids...)
	rows, err := s.db.QueryContext(ctx,
		`SELECT s.game_id, s.seat, s.user_id, ss.result, COALESCE(g.ended_at, gs.computed_at)
		 FROM seats s
		 JOIN seat_stats ss ON ss.game_id = s.game_id AND ss.seat = s.seat
		 JOIN game_stats gs ON gs.game_id = s.game_id
		 JOIN games g ON g.id = s.game_id
		 WHERE s.user_id IN (`+marks+`) AND s.bot_tier IS NULL AND s.agent_client IS NULL
		   AND s.game_id IN (SELECT game_id FROM seats WHERE user_id IN (`+marks+`)
		                     AND bot_tier IS NULL AND agent_client IS NULL
		                     GROUP BY game_id HAVING COUNT(DISTINCT user_id) >= 2)
		 ORDER BY s.game_id, s.seat`, args...)
	if err != nil {
		return nil, fmt.Errorf("gamestats: prior games: %w", err)
	}
	type table struct {
		at     int64
		users  []string
		bySeat map[int]string
		winner string
	}
	tables := map[string]*table{}
	var order []string
	for rows.Next() {
		var (
			id, user, result string
			seat             int
			at               int64
		)
		if err := rows.Scan(&id, &seat, &user, &result, &at); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("gamestats: scan prior games: %w", err)
		}
		t := tables[id]
		if t == nil {
			t = &table{at: at, bySeat: map[int]string{}}
			tables[id] = t
			order = append(order, id)
		}
		t.users = append(t.users, user)
		t.bySeat[seat] = user
		if Result(result) == ResultWin {
			t.winner = user
		}
	}
	if err := closeRows(rows); err != nil {
		return nil, fmt.Errorf("gamestats: prior games: %w", err)
	}
	var out []PriorGame
	for _, id := range order {
		t := tables[id]
		games, err := s.matchGamesOf(ctx, id)
		if err != nil {
			return nil, err
		}
		if len(games) == 0 {
			out = append(out, PriorGame{At: t.at, Users: t.users, Winner: t.winner})
			continue
		}
		for _, mg := range games {
			w := ""
			if mg.seat.Valid {
				w = t.bySeat[int(mg.seat.Int64)]
			}
			out = append(out, PriorGame{At: t.at, No: mg.no, Users: t.users, Winner: w})
		}
	}
	return out, nil
}

type matchGameWinner struct {
	no   int
	seat sql.NullInt64
}

// matchGamesOf is a best-of-three table's games, in order; none for a
// best-of-one.
func (s *SQLStore) matchGamesOf(ctx context.Context, id string) ([]matchGameWinner, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT game_no, CASE WHEN outcome = 'win' THEN winner_seat END FROM match_games WHERE game_id = ? ORDER BY game_no`, id)
	if err != nil {
		return nil, fmt.Errorf("gamestats: prior match games: %w", err)
	}
	var out []matchGameWinner
	for rows.Next() {
		var mg matchGameWinner
		if err := rows.Scan(&mg.no, &mg.seat); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("gamestats: scan prior match games: %w", err)
		}
		out = append(out, mg)
	}
	if err := closeRows(rows); err != nil {
		return nil, fmt.Errorf("gamestats: prior match games: %w", err)
	}
	return out, nil
}

var _ PriorGamesReader = (*SQLStore)(nil)
