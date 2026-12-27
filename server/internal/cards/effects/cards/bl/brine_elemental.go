package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Brine Elemental — Creature — Elemental {4}{U}{U}, 5/4 (Onslaught, S82 gap
// batch c013, #5553):
//
//	"Morph {5}{U}{U}
//	 When this creature is turned face up, each opponent skips their next
//	 untap step."
//
// Morph is the keyword's declaration (CR 702.37). The trigger is Dovin's
// one-shot skip (CR 614.10) recorded for every opponent still in the game; each
// skips only their own next untap step. At a Two-Headed Giant table the opposing
// team skips its next untap step once (CR 805.8).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "0e7b02fd-f2a3-493c-939b-ff9bca337774",
		Name:             "Brine Elemental",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{5}{U}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisIsTurnedFaceUp("Brine Elemental — each opponent skips their next untap step", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				// One effect: at a Two-Headed Giant table the opposing
				// team skips its next untap step once (CR 805.8).
				g.SkipNextStepForPlayersForEffect(ctx.Opponents(), game.StepUntap, ctx.Source(), "Brine Elemental — that player skips their next untap step")
				return nil
			}),
		},
	})
}
