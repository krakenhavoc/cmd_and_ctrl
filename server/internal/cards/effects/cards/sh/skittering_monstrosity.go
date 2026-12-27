package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Skittering Monstrosity — Creature — Horror {3}{B}{B}, 5/5 (Time Spiral, #5596):
//
//	"When you cast a creature spell, sacrifice this creature."
//
// A cast watch on the controller's creature spells (Battery Bearer's): it
// triggers only for a spell cast while the Monstrosity is on the battlefield, so
// its own cast does not. The sacrifice does nothing if it has left the
// battlefield by the time the trigger resolves (Skulking Ghost's, CR 701.21a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c6cd6934-b661-455a-8de5-ceb920664bbe",
		Name:         "Skittering Monstrosity",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.Creature(), "Skittering Monstrosity — sacrifice this creature", effects.Do(effects.SacrificeThisPermanent{})),
		},
	})
}
