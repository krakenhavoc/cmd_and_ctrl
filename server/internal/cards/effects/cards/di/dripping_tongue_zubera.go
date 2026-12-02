package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dripping-Tongue Zubera — Creature — Zubera Spirit {1}{G}, 1/2 (Champions of
// Kamigawa, S82 #5603):
//
//	"When this creature dies, create a 1/1 colorless Spirit creature token
//	 for each Zubera that died this turn."
//
// The count is the turn's Zubera deaths (ZuberaThatDiedThisTurn), this one
// included, read as the trigger resolves; each Zubera that dies triggers its
// own copy.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "78b1cb2d-1b48-4068-b6f3-8727ef9e8080",
		Name:         "Dripping-Tongue Zubera",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Dripping-Tongue Zubera — create a 1/1 colorless Spirit token for each Zubera that died this turn",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateToken{Template: effects.TokenCard("1/1 colorless Spirit"), N: effects.ZuberaThatDiedThisTurn(g, item)}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
