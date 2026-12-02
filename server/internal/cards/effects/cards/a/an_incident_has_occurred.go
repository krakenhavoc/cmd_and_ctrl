package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// An Incident Has Occurred — {1}{G} Sorcery (Unfinity, S82 #6479):
//
//	"Choose one or both —
//	 • Destroy target creature with flying.
//	 • Destroy target Attraction. (It's put into its owner's junkyard.)
//	 You may apologize. If you do, you gain 3 life."
//
// Molten Rebuke's "one or both" shape. "Apologize" is something the player does
// at the table: as the spell finishes resolving its caster is asked whether they
// do, on their word, and gains 3 life on a yes (the card trusts the table the
// same way; there is nothing for the engine to verify).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bcf5a931-6ce8-4721-98ab-8bd295f26a13",
		Name:         "An Incident Has Occurred",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Modes: effects.ChooseN("Choose one or both", 1, 2,
			effects.Mode("Destroy target creature with flying.", effects.TargetCreature("target creature with flying", effects.HasKeyword("flying"))),
			effects.Mode("Destroy target Attraction.", effects.TargetPermanent("target Attraction", effects.Attraction())),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for occ := range ctx.Modes() {
				for _, t := range ctx.ModeTargets(occ) {
					if t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
						continue
					}
					if err := (effects.DestroyTarget{Target: t.ID}).Apply(ctx.AsGroupMember()); err != nil {
						return err
					}
				}
			}
			return effects.MayChoice{
				Question: "An Incident Has Occurred — do you apologize? (say sorry to the table)",
				YesLabel: "I apologize",
				NoLabel:  "I don't",
				Then:     anIncidentHasOccurredApology,
			}.Apply(ctx)
		},
	})
}

// anIncidentHasOccurredApology is "if you do, you gain 3 life". An on-disk key:
// never renamed, never reused.
var anIncidentHasOccurredApology = effects.MayYes("confirm/f015-an-incident-has-occurred-apologize", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
	return effects.GainLife{Player: ctx.Controller(), Amount: 3}.Apply(ctx)
})
