package game

import "github.com/google/uuid"

// archenemy_opponent_cast.go — "if no opponent cast a spell since your last
// turn ended" (I Bask in Your Silent Awe, GAP7 batch f219, seam S7-19, ADR
// 0231, #6479).
//
// The span crosses every other player's turn, and the per-turn cast tally is
// replaced as each turn begins, so the answer is read off the event log, which
// is kept whole for the game and travels with the snapshot: a spell cast is an
// EventCast whose Actor is the caster, and each turn is an EventTurnBegan whose
// Actor is its active player. No state of its own is kept, so no snapshot shape
// changes.

// OpponentCastSinceYourLastTurnEndedForEffect reports whether a player other
// than `player` cast a spell since `player`'s last turn ended, read as that
// player's turn is in progress (their upkeep): the spells cast during the
// turns of everyone else since the turn of theirs before this one. Spells cast
// during their own previous turn do not count (it had not ended), nor do those
// of this turn so far. A player (other than the starting player, whose first turn is
// the game's opening) who has taken no turn before this one is asked of the
// whole game so far, as Marchesa's "since your last turn" is.
//
// Caller must hold g.mu (read or write).
func (g *Game) OpponentCastSinceYourLastTurnEndedForEffect(player uuid.UUID) bool {
	var casts []int       // indices of casts by others, newest first
	firstOtherBegan := -1 // the oldest other player's turn start seen so far
	inCurrent := true     // still walking back through this turn
	for i := len(g.Events) - 1; i >= 0; i-- {
		ev := g.Events[i]
		switch ev.Kind {
		case EventCast:
			if ev.Actor != player && !inCurrent {
				casts = append(casts, i)
			}
		case EventTurnBegan:
			switch {
			case ev.Actor == player && inCurrent:
				// This turn's beginning: everything after it was cast this turn.
				inCurrent = false
			case ev.Actor == player:
				// The player's previous turn began here. Only casts after the
				// first turn of someone else that followed it count: those
				// before it happened during the player's own turn.
				for _, c := range casts {
					if firstOtherBegan >= 0 && c > firstOtherBegan {
						return true
					}
				}
				return false
			case !inCurrent:
				firstOtherBegan = i
			}
		}
	}
	// No turn of the player's before this one is on the log. The starting
	// player's first turn begins with the game and emits no turn event, so
	// for them it ended where the first other player's turn began; anyone
	// else is asked of the whole game so far.
	if g.StartingSeat >= 0 && g.StartingSeat < len(g.Seats) && g.Seats[g.StartingSeat] != nil &&
		g.Seats[g.StartingSeat].ID == player && firstOtherBegan >= 0 {
		for _, c := range casts {
			if c > firstOtherBegan {
				return true
			}
		}
		return false
	}
	return len(casts) > 0
}
