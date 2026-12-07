package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Reaper King Avatar — Vanguard (MTGO Vanguard, hand -2, life -5):
//
//	"Each creature you control gets +1/+1 for each of its colors."
//
// A layer 7c static of a vanguard, working from its owner's command zone (CR
// 902.7, ADR 0232), over each creature its owner controls: the count is of
// the colors the creature has as the earlier layers leave it (CR 613.1e puts
// color changes before layer 7), so a color-changing effect moves the bonus.
// A colorless creature has no colors (CR 105.2c) and gets +0/+0; a creature
// of five colors gets +5/+5. No simplification.
func init() {
	anthem := game.StaticAbility{
		Label:     "Each creature you control gets +1/+1 for each of its colors.",
		Layer:     game.Layer7PT,
		SubLayer:  game.SubLayer7C_Modify,
		AppliesTo: effects.CreaturesYouControl,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			seen := map[string]bool{}
			for _, col := range c.Colors {
				if col != "" && col != "C" {
					seen[col] = true
				}
			}
			c.Power += len(seen)
			c.Toughness += len(seen)
		},
	}
	effects.Register(effects.Spec{
		OracleID:     "7642a5d4-3889-42bc-87cc-0240ee9b3df6",
		Name:         "Reaper King Avatar",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{anthem},
	})
}
