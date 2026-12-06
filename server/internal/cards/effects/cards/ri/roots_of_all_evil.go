package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Roots of All Evil — Scheme (Archenemy: Nicol Bolas, GAP7 batch f221, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, create five 1/1 green Saproling
//	 creature tokens."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "16221a43-f6f7-4a76-93bc-cc3d3c367d75",
		Name:         "Roots of All Evil",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("Roots of All Evil — create five 1/1 green Saprolings",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 green Saproling"), N: 5})),
		},
	})
}
