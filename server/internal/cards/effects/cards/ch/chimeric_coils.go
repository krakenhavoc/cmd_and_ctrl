package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chimeric Coils — Artifact {1} (Fifth Dawn, #5604):
//
//	"{X}{1}: This artifact becomes an X/X Construct artifact creature.
//	 Sacrifice it at the beginning of the next end step."
//
// No duration is printed, so the change lasts (CR 611.2a, BecomeArtifactCreature)
// and the delayed sacrifice (Brackwater Elemental's) ends it, only while it
// is still this permanent (CR 400.7). X is the announced X and may be 0.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dd42b9eb-c341-4712-88ee-fce38aace663",
		Name:         "Chimeric Coils",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}{1}: This artifact becomes an X/X Construct artifact creature. Sacrifice it at the beginning of the next end step.",
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Cost:    effects.ManaCost("{X}{1}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				ctx := effects.NewContext(g, item)
				x := max(item.XValue, 0)
				if err := (effects.BecomeArtifactCreature{
					Target:       item.SourceCardID,
					Subtypes:     ctx.TextSubtypes("Construct"),
					SetPower:     x,
					SetToughness: x,
					Label:        "Chimeric Coils — an X/X Construct artifact creature",
				}).Apply(ctx); err != nil {
					return err
				}
				return effects.OldB507SacrificeThisAtTheNextEndStep("Chimeric Coils — sacrifice it")(g, item)
			},
		}},
	})
}
