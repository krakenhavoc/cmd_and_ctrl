package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Primitive Justice — Sorcery {1}{R} (Alliances, #5634):
//
//	"As an additional cost to cast this spell, you may pay {1}{R} and/or
//	 {1}{G} any number of times.
//	 Destroy target artifact. For each additional {1}{R} you paid, destroy
//	 another target artifact. For each additional {1}{G} you paid, destroy
//	 another target artifact, and you gain 1 life."
//
// Two optional costs, each paid any number of times (CR 601.2b; the
// multikicker shape, under keys of their own, since neither is kicker),
// capped at 20 payments each, as Multikicker is: the cap is the engine's,
// far above what a board pays for. The target clause is
// CountedByOptionalPayments: one artifact plus one for each payment of
// either cost, fixed before targets are chosen (CR 601.2c). Each target
// still legal as the spell resolves is destroyed, and the caster gains 1
// life for each {1}{G} paid.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cf38ac6e-e370-4ca5-90cd-26a1b812c63a",
		Name:         "Primitive Justice",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OptionalCosts: []game.AdditionalCost{
			{Optional: true, Key: primitiveJusticeRedKey, ManaCost: "{1}{R}", Repeat: 20, Label: "Pay {1}{R}: destroy another target artifact"},
			{Optional: true, Key: primitiveJusticeGreenKey, ManaCost: "{1}{G}", Repeat: 20, Label: "Pay {1}{G}: destroy another target artifact, and you gain 1 life"},
		},
		Targets: effects.CountedByOptionalPayments(effects.TargetPermanent("target artifact", effects.Artifact())),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				if err := (effects.DestroyTarget{Target: t.ID}).Apply(ctx); err != nil {
					return err
				}
			}
			if n := ctx.OptionalCostTimes(primitiveJusticeGreenKey); n > 0 {
				return effects.GainLife{Player: ctx.Controller(), Amount: n}.Apply(ctx)
			}
			return nil
		},
	})
}

// The two costs' keys: on-disk identities (a paid record names the cost
// by its position; a resolution asks by key), never renamed or reused.
const (
	primitiveJusticeRedKey   = "primitive-justice/1r"
	primitiveJusticeGreenKey = "primitive-justice/1g"
)
