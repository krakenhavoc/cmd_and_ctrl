package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// emperor_deploy_engine.go is #10395: the emperor keeps at home a creature
// whose rows work off its controller's own spells.
//
// deployMove sends the emperor's highest-power creature to a general
// beside an opponent, reading power alone. A deploy changes the
// creature's controller, and with it the "you" its rows read: Sai, Master
// Thopterist's Thopters come from its controller's artifact spells,
// Young Pyromancer's Elementals from its controller's instants and
// sorceries, Stormcatch Mentor's discount and Veyran's extra triggers
// from its controller's casts. The emperor's deck is the one built to
// feed them, and it goes on casting those spells after the deploy: in
// seed 61962301 the emperor deployed its commander Sai, then cast six
// artifact spells that made no Thopter. So such a creature stays home,
// and the next-strongest body goes instead, or none.
//
// It is read with Config.EmperorDeployLasting, the switch that already
// keeps at home what serves the emperor better there (a land animated
// for the turn).

// castEngine reports whether creature c's rows work off its controller's
// own spells: a triggered row that fires on its controller's casts
// (`you_cast`), a static row that discounts its controller's spells, or
// a card that makes its controller's instant and sorcery triggers fire
// again.
func castEngine(c *protocol.CardView) bool {
	if c == nil {
		return false
	}
	if c.Purpose != nil && c.Purpose.InstantSorceryExtraTriggers > 0 {
		return true
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Discounts != nil {
			return true
		}
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "you_cast" {
			return true
		}
	}
	return false
}
