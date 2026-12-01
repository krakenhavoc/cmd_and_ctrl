package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Magma Giant — Creature — Giant {5}{R}{R}, 5/5 (Commander 2015, S82 gap batch
// c012, #5546):
//
//	"When this creature enters, it deals 2 damage to each creature and each
//	 player."
//
// Wail of the Nim's one damage instance to every creature and every player
// (B23DamageEachCreatureAndEachPlayer), the Giant as the source, itself and
// its controller included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f71d8073-d265-4387-8d08-0b9815fd2242",
		Name:         "Magma Giant",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(
				effects.WhenThisEnters("Magma Giant — 2 damage to each creature and each player",
					func(g *game.Game, item *game.StackItem) error {
						return effects.B23DamageEachCreatureAndEachPlayer(effects.NewContext(g, item), 2)
					}),
				game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 2}}),
		},
	})
}
