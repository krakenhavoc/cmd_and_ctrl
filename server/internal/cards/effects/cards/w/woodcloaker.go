package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Woodcloaker — Creature — Elf {5}{G}, 3/3 (Scourge, S82 gap batch d030,
// #5608):
//
//	"Morph {2}{G}{G}
//	 When this creature is turned face up, target creature gains trample until
//	 end of turn."
//
// The trigger is Horde Ambusher's turned-face-up trigger with a target (CR
// 708.8); the target is chosen as it goes on the stack and is judged again as
// it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "92d17a26-bf73-4b62-b826-4cbe913d5c5e",
		Name:             "Woodcloaker",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{G}{G}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisIsTurnedFaceUp("Woodcloaker — target creature gains trample until end of turn", func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"trample"}, Label: "Woodcloaker — trample"}.Apply(ctx)
				}),
				effects.TargetCreature("target creature")),
		},
	})
}
