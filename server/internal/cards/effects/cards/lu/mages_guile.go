package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mage's Guile — Instant {1}{U} (Onslaught, S82 gap batch d046, #5610):
//
//	"Target creature gains shroud until end of turn. (It can't be the target of
//	 spells or abilities.)
//	 Cycling {U}"
//
// Skyshroud Blessing's shroud grant (CR 702.18a, 611.2c) on one target, and the
// shared Cycling cost (CR 702.29).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f371cdaf-7ab8-4555-8c96-61dfbf8c0179",
		Name:         "Mage's Guile",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose: game.Purpose{
			Answers: game.AnswerProtect,
			Targets: game.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "shroud")),
		},
		Activated: []effects.ActivatedAbility{effects.Cycling("{U}")},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id := effects.FirstLegalCardTarget(ctx)
			if id == (game.Card{}).InstanceID {
				return nil
			}
			return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"shroud"}, Label: "Mage's Guile — shroud until end of turn"}.Apply(ctx)
		},
	})
}
