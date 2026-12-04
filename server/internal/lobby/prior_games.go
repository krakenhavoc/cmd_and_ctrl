package lobby

// prior_games.go — C2's own game history for the cards that read other
// games (S7-30, #6479, owner answer Q14 (a)). As a table starts, the
// lobby asks the statistics store about the people seated at it and
// stamps each seat with game.SetPriorGames. The engine never calls out:
// the history is plain data on the seat from then on.

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/gamestats"
)

// priorGamesTimeout bounds the one read a start makes. A start that
// cannot read the history starts without it.
const priorGamesTimeout = 3 * time.Second

// priorGamesFor reads the history of table id's people: for each seat,
// by player ID, the games its person lost to each other seat's person
// since they last won a game against them. Nil when there is nothing to
// read (no database, a practice table, fewer than two signed-in people,
// a table already started). It takes l.mu only to copy the seats, and
// reads the store without it, so the caller must not hold l.mu.
func (l *Lobby) priorGamesFor(id uuid.UUID) map[uuid.UUID]map[uuid.UUID]int {
	l.mu.Lock()
	entry, ok := l.games[id]
	reader, _ := l.gameStats.(gamestats.PriorGamesReader)
	if !ok || reader == nil || entry.practice || entry.room == nil ||
		entry.room.Game.CurrentState() != game.StateLobby {
		l.mu.Unlock()
		return nil
	}
	players := map[string][]uuid.UUID{}
	var users []string
	for _, s := range entry.meta.Players {
		// A bot's or an agent's seat is nobody's (as in ForUser).
		if s.UserID == "" || s.IsBot || s.IsAgent {
			continue
		}
		if players[s.UserID] == nil {
			users = append(users, s.UserID)
		}
		players[s.UserID] = append(players[s.UserID], s.PlayerID)
	}
	l.mu.Unlock()
	if len(users) < 2 {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), priorGamesTimeout)
	defer cancel()
	games, err := reader.PriorGames(ctx, users)
	if err != nil {
		slog.Default().Warn("prior games: read failed; the table starts without its history", "game_id", id, "err", err)
		return nil
	}
	out := map[uuid.UUID]map[uuid.UUID]int{}
	for user, against := range gamestats.LostToSinceLastWin(games, users) {
		for other, n := range against {
			for _, pid := range players[user] {
				for _, opp := range players[other] {
					if out[pid] == nil {
						out[pid] = map[uuid.UUID]int{}
					}
					out[pid][opp] = n
				}
			}
		}
	}
	return out
}

// stampPriorGames writes priorGamesFor's answer onto the engine's seats.
// A seat that left between the read and the start is simply not found.
func stampPriorGames(g *game.Game, history map[uuid.UUID]map[uuid.UUID]int) {
	for pid, lostTo := range history {
		_ = g.SetPriorGames(pid, lostTo)
	}
}
