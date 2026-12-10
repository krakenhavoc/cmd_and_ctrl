package lobby

// games_won.go — "Magic games won that day" (S8-33, #6479, owner answer
// Q14 (a)), the rest of the history priorGamesFor reads: as a table
// starts, the lobby asks the statistics store how many games each
// signed-in person seated at it has won today (UTC) and stamps each seat
// with game.SetGamesWonOn. The engine never calls out.

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/gamestats"
)

// gamesWon is gamesWonTodayFor's answer: the UTC day it read and, by
// player ID, the games the seat's person won on it.
type gamesWon struct {
	day   string
	seats map[uuid.UUID]int
}

// gamesWonTodayFor reads, for each signed-in seat of table id, the
// games its person has won today. Nil when there is nothing to read (no
// database, a practice table, no signed-in person, a table already
// started). Like priorGamesFor, the caller must not hold l.mu.
func (l *Lobby) gamesWonTodayFor(id uuid.UUID) *gamesWon {
	l.mu.Lock()
	entry, ok := l.games[id]
	reader, _ := l.gameStats.(gamestats.GamesWonReader)
	if !ok || reader == nil || entry.practice || entry.room == nil ||
		entry.room.Game.CurrentState() != game.StateLobby {
		l.mu.Unlock()
		return nil
	}
	players := map[string][]uuid.UUID{}
	var users []string
	for _, s := range entry.meta.Players {
		if s.UserID == "" || s.IsBot || s.IsAgent {
			continue
		}
		if players[s.UserID] == nil {
			users = append(users, s.UserID)
		}
		players[s.UserID] = append(players[s.UserID], s.PlayerID)
	}
	l.mu.Unlock()
	if len(users) == 0 {
		return nil
	}
	now := time.Now().UTC()
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	ctx, cancel := context.WithTimeout(context.Background(), priorGamesTimeout)
	defer cancel()
	won, err := reader.GamesWon(ctx, users, from.UnixMilli(), from.AddDate(0, 0, 1).UnixMilli())
	if err != nil {
		slog.Default().Warn("games won today: read failed; the table starts without it", "game_id", id, "err", err)
		return nil
	}
	out := &gamesWon{day: game.DayOf(from), seats: map[uuid.UUID]int{}}
	for user, n := range won {
		for _, pid := range players[user] {
			out.seats[pid] = n
		}
	}
	return out
}

// stampGamesWon writes gamesWonTodayFor's answer onto the engine's seats.
func stampGamesWon(g *game.Game, won *gamesWon) {
	if won == nil {
		return
	}
	for pid, n := range won.seats {
		_ = g.SetGamesWonOn(pid, won.day, n)
	}
}
