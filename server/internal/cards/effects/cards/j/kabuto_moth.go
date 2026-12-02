package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kabuto Moth — Creature — Spirit {2}{W}, 1/2 (Champions of Kamigawa, #5603):
//
//	"Flying
//	 {T}: Target creature gets +1/+2 until end of turn."
//
// A {T} ability (CR 302.6 summoning sickness applies) with a pump on any
// creature, itself included, picked as the ability goes on the stack. A target
// that has left by resolution gets nothing (CR 608.2b); the bonus ends in the
// cleanup step (CR 514.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "537a255c-a77b-4691-9461-68efb1aba7d4",
		Name:            "Kabuto Moth",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Target creature gets +1/+2 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Targets: game.ForTargets(effects.BenefitUntilEOT(0, 1, 2))},
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if target := effects.FirstLegalBattlefieldTarget(ctx); target != uuid.Nil {
					return effects.BoostUntilEOT{Target: target, Power: 1, Toughness: 2, Label: "Kabuto Moth — +1/+2 until end of turn"}.Apply(ctx)
				}
				return nil
			},
		}},
	})
}
