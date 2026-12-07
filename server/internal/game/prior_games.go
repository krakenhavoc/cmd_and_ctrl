package game

import (
	"time"

	"github.com/google/uuid"
)

// prior_games.go — "other games": C2's own game history (S7-30, #6479).
//
// A handful of Un cards read games other than the one in play: Gus's
// "for each Magic game you have lost to one of your opponents since you
// last won a game against them". The owner's answer to Q14 was (a): read
// C2's own game history (gamestats) for games won or lost, and leave
// "this match", "next game" and banking to a later game out.
//
// The shape is data, not a route to a store. The lobby reads the history
// once, as the table starts, and stamps each seat with a plain map
// (SetPriorGames): for every opponent at this table, how many games this
// person lost to that opponent's person since they last won a game
// against them. The engine never calls out. The map rides the snapshot,
// Clone and a restart, so a restored table reads what it read at Start.
//
// A game of THIS table's match (ADR 0222, best of three) is history too
// by the time the next game begins, and it is in the game already:
// GamesLostToSinceLastWinLocked folds Match.Games on top of the stamped
// count, so the stamp never has to be rewritten mid-table.
//
// A guest, a bot or an agent seat has no history C2 can attribute to a
// person, and reads zero, as does every seat at a table with no database.

// SetPriorGames stamps a seat's history before the table starts:
// lostTo maps an opponent's player ID at this table to the games the
// seat's person lost to that opponent's person since they last won a
// game against them. Entries for the seat itself, for an unknown player
// or with a count below one are dropped. Lobby state only, like SetBot:
// the history is what it was when the table started. Unknown player →
// ErrPlayerNotFound.
func (g *Game) SetPriorGames(playerID uuid.UUID, lostTo map[uuid.UUID]int) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateLobby {
		return ErrGameNotInLobby
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return ErrPlayerNotFound
	}
	var out map[uuid.UUID]int
	for opp, n := range lostTo {
		if n < 1 || opp == playerID || g.playerByIDLocked(opp) == nil {
			continue
		}
		if out == nil {
			out = make(map[uuid.UUID]int, len(lostTo))
		}
		out[opp] = n
	}
	p.LostToSinceLastWin = out
	return nil
}

// GamesLostToSinceLastWinLocked is "each Magic game you have lost to
// <opponent> since you last won a game against them" for `player`: the
// count stamped at Start, then every finished game of this table's match
// in order, where a game the opponent won adds one and a game the player
// won starts the count again. A drawn game, or one a third player won,
// changes nothing: the player lost it, but not to that opponent.
//
// Caller must hold g.mu (read or write).
func (g *Game) GamesLostToSinceLastWinLocked(player, opponent uuid.UUID) int {
	p := g.playerByIDLocked(player)
	if p == nil || player == opponent {
		return 0
	}
	n := p.LostToSinceLastWin[opponent]
	if g.Match != nil {
		for _, mg := range g.Match.Games {
			if mg.Kind != OutcomeWin {
				continue
			}
			switch mg.Winner {
			case opponent:
				n++
			case player:
				n = 0
			}
		}
	}
	return n
}

// dayLayout is the UTC calendar day a "that day" reads (S8-33).
const dayLayout = "2006-01-02"

// Today is the current UTC calendar day, as GamesWonOn and
// MatchGame.EndedOn key it. Ghazbán Ogress's "that day" is the day its
// ability resolves on, read from the server clock (Q11 (a)).
func Today() string { return time.Now().UTC().Format(dayLayout) }

// DayOf is the UTC calendar day of t, as Today keys it.
func DayOf(t time.Time) string { return t.UTC().Format(dayLayout) }

// SetGamesWonOn stamps a seat with the games its person won on `day`
// before the table started (S8-33, Q14 (a)): the lobby reads them from
// C2's game history as the table starts, like SetPriorGames. A count
// below one clears the day. Lobby state only. Unknown player →
// ErrPlayerNotFound.
func (g *Game) SetGamesWonOn(playerID uuid.UUID, day string, n int) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateLobby {
		return ErrGameNotInLobby
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return ErrPlayerNotFound
	}
	if n < 1 {
		delete(p.GamesWonOn, day)
		if len(p.GamesWonOn) == 0 {
			p.GamesWonOn = nil
		}
		return nil
	}
	if p.GamesWonOn == nil {
		p.GamesWonOn = map[string]int{}
	}
	p.GamesWonOn[day] = n
	return nil
}

// GamesWonOnLocked is "Magic games <player> has won that day" for the
// UTC calendar day `day`: the count stamped at Start, plus every game of
// this table's match the player won that ended on that day. The game in
// progress has not been won by anyone yet. A guest, a bot or an agent
// seat has no stamped history and counts only this table's games.
//
// Caller must hold g.mu (read or write).
func (g *Game) GamesWonOnLocked(player uuid.UUID, day string) int {
	p := g.playerByIDLocked(player)
	if p == nil {
		return 0
	}
	n := p.GamesWonOn[day]
	if g.Match != nil {
		for _, mg := range g.Match.Games {
			if mg.Kind == OutcomeWin && mg.Winner == player && mg.EndedOn == day {
				n++
			}
		}
	}
	return n
}

// copyDayIntMap deep-copies a per-day count map (Player.GamesWonOn).
func copyDayIntMap(in map[string]int) map[string]int {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]int, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
