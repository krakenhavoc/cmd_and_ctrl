package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Need for Speed — Enchantment {R} (Odyssey, S82 gap batch d017, #5613):
//
//	"Sacrifice a land: Target creature gains haste until end of turn."
//
// The land is the cost (paid at announce, CR 602.2b); the target is chosen as
// the ability is put on the stack.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8894ab96-17e1-41d8-a4fb-28b510807394",
		Name:         "Need for Speed",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice a land: Target creature gains haste until end of turn.",
			Cost:    effects.SacrificeN(1, "a land", effects.Land()),
			Targets: effects.TargetCreature("target creature"),
			Purpose: effects.ForTargets(game.TargetPurpose{Slot: 0, UntilEndOfTurn: game.TargetBenefit}),
			Effect:  effects.S82OldB726TargetGainsKeywordUntilEOT("Need for Speed", "haste"),
		}},
	})
}
