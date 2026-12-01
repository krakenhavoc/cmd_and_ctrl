package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Strength in Numbers — Instant {1}{G} (Conspiracy: Take the Crown, S82 gap
// batch c010, #5540):
//
//	"Until end of turn, target creature gains trample and gets +X/+X, where X
//	 is the number of attacking creatures."
//
// X is counted as the spell resolves (CR 608.2h), every attacking creature of
// every player, the target included; the +X/+X is fixed then. A target that
// is no longer legal gets nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "23195903-04e1-4461-a4ac-f0ce39f21c20",
		Name:         "Strength in Numbers",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump | game.AnswerCombatGrant, Targets: game.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "trample"))},
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			x := len(effects.AttackingCreatures(ctx.Game))
			if err := (effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"trample"}, Label: "Strength in Numbers — trample"}).Apply(ctx); err != nil {
				return err
			}
			return effects.BoostUntilEOT{Target: id, Power: x, Toughness: x, Label: "Strength in Numbers — +X/+X"}.Apply(ctx)
		},
	})
}
