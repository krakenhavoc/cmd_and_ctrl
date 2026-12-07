package game

import "github.com/google/uuid"

// commander_tax_reset.go — S82 GAP7 seam S7-22 (#6479): "the commander tax on
// each of your commanders is reduced back to zero" (Shedding Snake).
//
//	903.8  A player may cast a commander from the command zone. [...] A
//	       commander cast from the command zone costs an additional {2} for
//	       each previous time the player casting it has cast it from the
//	       command zone that game.
//
// The tax is Player.CommanderCasts, keyed by the commander card; clearing a
// commander's entry starts its count of previous casts over, as
// MakeCommanderForEffect does for a card that has just become a commander.

// ResetCommanderTaxForEffect sets the commander tax of every commander
// `owner` owns back to {0} and reports how many commanders had a tax to
// reset. A player with no commander resets nothing.
//
// Caller must hold g.mu in write mode.
func (g *Game) ResetCommanderTaxForEffect(owner uuid.UUID) int {
	p := g.playerByIDLocked(owner)
	if p == nil || len(p.CommanderCasts) == 0 {
		return 0
	}
	n := 0
	for _, id := range g.OwnedCommandersForEffect(owner) {
		if p.CommanderCasts[id] > 0 {
			n++
		}
		delete(p.CommanderCasts, id)
	}
	return n
}
