package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fever Charm — Instant {R} (Onslaught):
//
//	"Choose one —
//	 • Target creature gains haste until end of turn.
//	 • Target creature gets +2/+0 until end of turn.
//	 • Fever Charm deals 3 damage to target Wizard creature."
//
// Chaos Charm's shape: three modes, each with its own clause, the one
// legal target read as the spell resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d0b08a7b-8c9c-4440-9331-5a24917423ca",
		Name:         "Fever Charm",
		Purpose:      game.Purpose{Answers: game.AnswerPump | game.AnswerRemove | game.AnswerCombatGrant},
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.Mode("Target creature gains haste until end of turn.", effects.TargetCreature("target creature")),
				effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "haste"))),
			effects.ModeWithPurpose(effects.Mode("Target creature gets +2/+0 until end of turn.", effects.TargetCreature("target creature")),
				effects.ForTargets(effects.BenefitUntilEOT(0, 2, 0))),
			effects.ModeWithPurpose(effects.Mode("Fever Charm deals 3 damage to target Wizard creature.", effects.TargetCreature("target Wizard creature", effects.OfCreatureType("Wizard"))),
				effects.ForTargets(effects.DamageToTarget(0, 3))),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			switch {
			case ctx.HasMode(0):
				return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"haste"}, Label: "Fever Charm — haste"}.Apply(ctx)
			case ctx.HasMode(1):
				return effects.BoostUntilEOT{Target: id, Power: 2, Label: "Fever Charm — +2/+0"}.Apply(ctx)
			case ctx.HasMode(2):
				return effects.DealDamage{Source: ctx.Source(), Target: id, Amount: 3}.Apply(ctx)
			}
			return nil
		},
	})
}
