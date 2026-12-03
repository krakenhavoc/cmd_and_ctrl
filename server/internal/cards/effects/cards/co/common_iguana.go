package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Common Iguana — Host Creature — Lizard {1}{R}, 1/3 (Unstable, #6479
// f152):
//
//	"When this creature enters, you may discard a card. If you do, draw a
//	 card."
//
// A host (S7-09, game/augment.go): the enters trigger is its host
// ability. The rummage is Boundary Lands Ranger's: the discard is a
// choice made as it resolves, and only a card actually discarded draws.
//
// No simplification.
func init() {
	const label = "Common Iguana — you may discard a card. If you do, draw a card"
	effects.Register(effects.Spec{
		OracleID:     "668c2c40-5334-493b-ae8e-913b26877732",
		Name:         "Common Iguana",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.WhenThisEnters(label, func(g *game.Game, item *game.StackItem) error {
				return effects.B39MayDiscardThenDraw(1, false, label, effects.DrawOneIfDiscarded)(effects.NewContext(g, item))
			})),
		},
	})
}
