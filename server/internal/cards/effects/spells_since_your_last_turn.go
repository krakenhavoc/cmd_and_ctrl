package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// NoncreatureSpellsCastSinceYourLastTurnBegan is "the number of noncreature
// spells you've cast since the beginning of your last turn" (Concert
// Kaboomist), under the owner's Q23 reading (docs/rulings/un-readings.md,
// #6479): on your own turn "your last turn" is the current one, and on
// another player's turn it is your most recent one.
//
// The span crosses other players' turns, and the per-turn cast tally is
// replaced as each turn begins, so it is read off the event log, which is
// kept whole for the game and travels with the snapshot (as
// game.OpponentCastSinceYourLastTurnEndedForEffect reads it): every
// EventCast whose Actor is the player after the newest EventTurnBegan whose
// Actor is the player. The starting player's first turn emits no turn event,
// so until their second turn the whole game is counted, which is that turn.
// A spell is noncreature as its card is read now, wherever it has gone
// (game.SorceriesCastThisTurnForEffect reads a spell's type the same way).
// Copies are never cast and are not counted (CR 707.10).
//
// Caller must hold g.mu (read or write).
func NoncreatureSpellsCastSinceYourLastTurnBegan(g *game.Game, player uuid.UUID) int {
	n := 0
	for i := len(g.Events) - 1; i >= 0; i-- {
		ev := g.Events[i]
		switch {
		case ev.Kind == game.EventTurnBegan && ev.Actor == player:
			return n
		case ev.Kind == game.EventCast && ev.Actor == player:
			if c, ok := g.LookupCardForEffect(ev.CardID); ok && !c.IsCreature() {
				n++
			}
		}
	}
	return n
}
