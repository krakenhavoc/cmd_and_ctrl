package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stalwart Speartail — Creature — Dinosaur {1}{R}{G}, 4/4 (Alchemy: Lost
// Caverns of Ixalan, S82 GAP7 f124, #6479):
//
//	"Enrage — Whenever Stalwart Speartail is dealt damage, other Dinosaurs you
//	 control and Dinosaur cards in your hand and library perpetually get +1/+1.
//	 Whenever Stalwart Speartail attacks, Stalwart Speartail deals 1 damage to
//	 each creature and each planeswalker."
//
// The enrage trigger fires once for each batch of damage dealt to it (the
// engine's enrage shape); it gives one perpetual +1/+1 (S7-04) to each other
// Dinosaur on the battlefield you control and to each Dinosaur card in the
// hand and the library. The attack trigger is one damage event to every
// creature and planeswalker, itself included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "35c516e7-4431-4f23-a8a7-dbc8c0bbb615",
		Name:         "Stalwart Speartail",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 1}},
		Triggered: []game.TriggeredAbility{
			effects.Cmdr2B08EnrageTrigger("Stalwart Speartail — Enrage: other Dinosaurs you control and Dinosaur cards in your hand and library perpetually get +1/+1", effects.Gap7F124SpeartailEnrage),
			effects.WheneverThisAttacks("Stalwart Speartail — deals 1 damage to each creature and each planeswalker",
				func(g *game.Game, item *game.StackItem) error {
					return effects.DamageEachMatching(effects.NewContext(g, item), effects.Or(effects.Creature(), effects.Planeswalker()), 1)
				}),
		},
	})
}
