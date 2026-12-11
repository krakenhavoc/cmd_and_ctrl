package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Strength of Cedars — Instant — Arcane {4}{G} (Champions of Kamigawa, #5603):
//
//	"Target creature gets +X/+X until end of turn, where X is the number of
//	 lands you control."
//
// X is counted as the spell resolves (CR 608.2h).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "61b29c75-00d0-4ddb-9e27-cfd47302830e",
		Name:         "Strength of Cedars",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0)), game.AnswerPump),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			x := effects.OldD119LandsYouControl(ctx.Game, item)
			return effects.BoostUntilEOT{Target: id, Power: x, Toughness: x, Label: "Strength of Cedars — +X/+X"}.Apply(ctx)
		},
	})
}
