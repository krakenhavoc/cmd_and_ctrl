package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cogmentor — Artifact Creature — Gnome Rigger {1}, 1/1 (Unstable, S82
// GAP7 f145, #6479):
//
//	"Flying
//	 {4}: Reassemble target Contraption you control. (Move it onto another
//	 one of your sprockets.)"
//
// Its controller chooses the other sprocket as the ability resolves
// (game.ReassembleContraptionForEffect).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5e2ad0e1-d422-4603-9d43-627ed8a34a0f",
		Name:            "Cogmentor",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{4}: Reassemble target Contraption you control.",
			Cost:    effects.ManaCost("{4}"),
			Targets: effects.BattlefieldSpec("contraption", "target Contraption you control", effects.And(effects.Contraption(), effects.YouControl())),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := ctx.ClauseTarget(0)
				if !ok {
					return nil
				}
				return g.ReassembleContraptionForEffect(ctx.Controller(), ctx.Source(), t.ID)
			},
		}},
	})
}
