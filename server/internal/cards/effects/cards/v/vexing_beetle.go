package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vexing Beetle — Creature — Insect {4}{G}, 3/3 (Legions, #5609):
//
//	"This spell can't be countered.
//	 This creature gets +3/+3 as long as no opponent controls a creature."
//
// CantBeCountered is Balustrade Wurm's. The static is a layer 7c +3/+3 on the
// Beetle alone, read continuously (CR 613.4c): it applies whenever no creature
// is controlled by anyone but the Beetle's controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "30d3645f-307d-4164-a8f0-336d484b5020",
		Name:            "Vexing Beetle",
		Completeness:    effects.CompletenessFull,
		CantBeCountered: true,
		Static: []game.StaticAbility{{
			Label:    "This creature gets +3/+3 as long as no opponent controls a creature.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
				return effects.SelfCreature(target, g, source) && effects.OldD037NoOpponentControlsACreature(g, source)
			},
			Apply: effects.PumpBy(3, 3),
		}},
	})
}
