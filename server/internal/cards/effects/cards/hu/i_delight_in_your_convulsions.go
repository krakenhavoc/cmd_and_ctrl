package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// I Delight in Your Convulsions — Scheme (Archenemy: Nicol Bolas, GAP7 batch
// f219, seam S7-19, #6479):
//
//	"When you set this scheme in motion, each opponent loses 3 life. You gain
//	 life equal to the life lost this way."
//
// Each opponent loses 3 life together (CR 119.3); the archenemy gains the life
// that was actually lost, which a replacement or "can't lose life" can lower
// (CR 119.7), read from what each loss applied.
//
// No simplification.
func init() {
	const name = "I Delight in Your Convulsions"
	effects.Register(effects.Spec{
		OracleID:     "8662a9bc-346b-45be-aa23-b67f081a344b",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — each opponent loses 3 life; you gain life equal to the life lost this way",
				func(g *game.Game, item *game.StackItem) error {
					return effects.B21DrainEachOpponentAndGainTheTotal(g, item, 3)
				}),
		},
	})
}
