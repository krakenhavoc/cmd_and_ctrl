package gamestats

// games_won.go — "Magic games won that day" (S8-33, #6479, owner answer
// Q14 (a)): Ghazbán Ogress compares how many games each player at the
// table has won on the day it enters. The lobby asks once, as a table
// starts, and stamps the engine's seats with the answer
// (game.SetGamesWonOn). Nothing is written.
//
// A game is a finished table at which the person held a seat that won,
// or, for a best-of-three, each game of it that seat won (match_games,
// ADR 0222 §3). A bot or an agent seat is nobody's.

import (
	"context"
	"fmt"
	"strings"
)

// GamesWonReader reads how many games each of `users` won among the
// tables that ended in [from, to) (Unix milliseconds). SQLStore
// implements it; a server with no database has no history.
type GamesWonReader interface {
	GamesWon(ctx context.Context, users []string, from, to int64) (map[string]int, error)
}

// GamesWon implements GamesWonReader. Only counts of one or more are
// returned.
func (s *SQLStore) GamesWon(ctx context.Context, users []string, from, to int64) (map[string]int, error) {
	var ids []any
	seen := map[string]bool{}
	for _, u := range users {
		if u != "" && !seen[u] {
			seen[u] = true
			ids = append(ids, u)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	marks := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := append(append([]any(nil), ids...), from, to)
	rows, err := s.db.QueryContext(ctx,
		`SELECT s.game_id, s.seat, s.user_id, ss.result
		 FROM seats s
		 JOIN seat_stats ss ON ss.game_id = s.game_id AND ss.seat = s.seat
		 JOIN game_stats gs ON gs.game_id = s.game_id
		 JOIN games g ON g.id = s.game_id
		 WHERE s.user_id IN (`+marks+`) AND s.bot_tier IS NULL AND s.agent_client IS NULL
		   AND COALESCE(g.ended_at, gs.computed_at) >= ? AND COALESCE(g.ended_at, gs.computed_at) < ?
		 ORDER BY s.game_id, s.seat`, args...)
	if err != nil {
		return nil, fmt.Errorf("gamestats: games won: %w", err)
	}
	type seat struct {
		game, user string
		no         int
		won        bool
	}
	var seats []seat
	for rows.Next() {
		var (
			st     seat
			result string
		)
		if err := rows.Scan(&st.game, &st.no, &st.user, &result); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("gamestats: scan games won: %w", err)
		}
		st.won = Result(result) == ResultWin
		seats = append(seats, st)
	}
	if err := closeRows(rows); err != nil {
		return nil, fmt.Errorf("gamestats: games won: %w", err)
	}
	out := map[string]int{}
	match := map[string][]matchGameWinner{}
	for _, st := range seats {
		games, ok := match[st.game]
		if !ok {
			if games, err = s.matchGamesOf(ctx, st.game); err != nil {
				return nil, err
			}
			match[st.game] = games
		}
		if len(games) == 0 {
			if st.won {
				out[st.user]++
			}
			continue
		}
		for _, mg := range games {
			if mg.seat.Valid && int(mg.seat.Int64) == st.no {
				out[st.user]++
			}
		}
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

var _ GamesWonReader = (*SQLStore)(nil)
