package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// counter_removed.go — "whenever one or more counters are removed from a
// permanent you control" (S8-29, #6479; Cloudsculpt Armorer).
//
// EventCounterPlaced fires for a placement and a removal alike and carries
// the count of its kind AFTER the change; the count before is the engine's
// read of the log (Game.CounterCountBeforeForEffect, #4865). A lower count
// after than before is a removal. No new event and nothing on Game.

// CountersRemovedFromYourPermanent is the trigger condition: ev removed one
// or more counters from a permanent on the battlefield that the source's
// controller controls.
func CountersRemovedFromYourPermanent(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventCounterPlaced || ev.Label == "" || ev.Target == uuid.Nil {
		return false
	}
	if CountersRemovedBy(ev, g) <= 0 {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.Target)
	return ok && OnBattlefield(g, ev.Target) && c.Controller == source.Controller
}

// CountersRemovedBy is how many counters the EventCounterPlaced ev removed
// from its target, or zero for a placement.
func CountersRemovedBy(ev game.Event, g *game.Game) int {
	if ev.Kind != game.EventCounterPlaced {
		return 0
	}
	return max(0, g.CounterCountBeforeForEffect(ev)-ev.Amount)
}
