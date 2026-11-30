package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// since_last_upkeep_history.go — "if it attacked or blocked since your last
// upkeep" (Shape of the Wiitigo, S82 #5458).
//
// The per-creature record the planner asked for is already kept: the event
// log (g.Events) is never trimmed and rides the snapshot, so it spans other
// players' turns, and Wiitigo reads its "has blocked or been blocked since
// your last upkeep" off it (OldB845BlockedSinceYourLastUpkeep). This is the
// same walk with the attack half added: an EventAttack names a creature
// DECLARED as an attacker (CR 508.3a, so a token put onto the battlefield
// attacking never "attacked"), and an EventBlock a creature that blocked
// (CR 509.3a). Nothing new is stored.

// AttackedOrBlockedSinceYourLastUpkeep reports whether the permanent `id`
// attacked or blocked since `controller`'s last upkeep, read as an ability
// of that player's current upkeep resolves. It walks the log back past the
// current upkeep (the first EventBeginUpkeep of `controller` it meets),
// stops at the one before it, and stops at the permanent's own entry, so an
// earlier object that shared the instance ID is not counted (CR 400.7).
// Caller must hold g.mu.
func AttackedOrBlockedSinceYourLastUpkeep(g *game.Game, id, controller uuid.UUID) bool {
	if id == uuid.Nil {
		return false
	}
	passedCurrent := false
	for i := len(g.Events) - 1; i >= 0; i-- {
		ev := g.Events[i]
		switch ev.Kind {
		case game.EventBeginUpkeep:
			if ev.Actor != controller {
				continue
			}
			if passedCurrent {
				return false
			}
			passedCurrent = true
		case game.EventETB:
			if ev.CardID == id {
				return false
			}
		case game.EventAttack, game.EventBlock:
			if ev.CardID == id {
				return true
			}
		}
	}
	return false
}
