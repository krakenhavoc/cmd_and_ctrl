package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Look Skyward and Despair — Scheme (Archenemy: Nicol Bolas, GAP7 batch f220,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, create a 5/5 red Dragon creature token
//	 with flying."
//
// The Dragon is the printed token (Dragon Spirit's sibling "5/5 red Dragon with
// flying"), created under the archenemy's control.
//
// No simplification.
func init() {
	const name = "Look Skyward and Despair"
	effects.Register(effects.Spec{
		OracleID:     "3d817987-79ee-40a9-891c-726d55df4e44",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — create a 5/5 red Dragon creature token with flying",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateToken{Controller: item.Controller, Template: effects.TokenCard("5/5 red Dragon with flying"), N: 1}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
