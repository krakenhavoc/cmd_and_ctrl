package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vitality Charm — Instant {G} (Onslaught, #5610):
//
//	"Choose one —
//	 • Create a 1/1 green Insect creature token.
//	 • Target creature gets +1/+1 and gains trample until end of turn.
//	 • Regenerate target Beast."
//
// Three bullets with their own targets (Abzan Charm's shape): Ant Queen's
// Insect token, a pump plus trample until end of turn, and Boneknitter's
// regeneration over the Beast creature type (a changeling counts).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "74f5b4a9-8358-40b1-b38a-e034e2b916ac",
		Name:         "Vitality Charm",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.ModeDoing("Create a 1/1 green Insect creature token.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.CreateToken{Template: effects.TokenCard("1/1 green Insect"), N: 1}.Apply(ctx)
				}), game.Purpose{Tokens: 1, CreatureTokens: 1}),
			effects.ModeWithPurpose(effects.ModeDoing("Target creature gets +1/+1 and gains trample until end of turn.",
				effects.TargetCreature("target creature"),
				effects.RfCreatureBModeTargetDoes(func(ctx *effects.Context, id uuid.UUID) error {
					if err := (effects.BoostUntilEOT{Target: id, Power: 1, Toughness: 1, Label: "Vitality Charm — +1/+1"}).Apply(ctx); err != nil {
						return err
					}
					return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"trample"}, Label: "Vitality Charm — trample until end of turn"}.Apply(ctx)
				})), effects.ForTargets(effects.BenefitUntilEOT(0, 1, 1, "trample"))),
			effects.ModeWithPurpose(effects.ModeDoing("Regenerate target Beast.",
				effects.TargetPermanent("target Beast", effects.HasSubtype("Beast")),
				effects.RfCreatureBModeTargetDoes(func(ctx *effects.Context, id uuid.UUID) error {
					return effects.Regenerate{Target: id}.Apply(ctx)
				})), game.Purpose{Answers: game.AnswerSurvive}),
		),
	})
}
