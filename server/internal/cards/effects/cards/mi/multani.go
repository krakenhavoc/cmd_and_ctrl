package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Multani — Vanguard (Vanguard series, hand -3, life -2):
//
//	"Creatures you control get +X/+0, where X is the number of cards in your
//	 hand."
//
// A layer 7c static of a vanguard, working from its owner's command zone (CR
// 902.7, ADR 0232), over the creatures its owner controls. X is read live each
// time the layers are worked out (CR 613.4c, 604.3), from the hand of the
// vanguard's owner, so it moves as cards are drawn, cast and discarded. No
// simplification.
func init() {
	anthem := game.StaticAbility{
		Label:     "Creatures you control get +X/+0, where X is the number of cards in your hand.",
		Layer:     game.Layer7PT,
		SubLayer:  game.SubLayer7C_Modify,
		AppliesTo: effects.CreaturesYouControl,
		Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
			c.Power += effects.CardsInHand(g, source.Controller)
		},
	}
	effects.Register(effects.Spec{
		OracleID:     "7892f444-3c37-4258-b0ce-66e8337066c7",
		Name:         "Multani",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{anthem},
	})
}
