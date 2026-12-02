package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Soratami Mirror-Guard — Creature — Moonfolk Wizard {3}{U}, 3/1 (Betrayers of
// Kamigawa, #5602):
//
//	"Flying
//	 {2}, Return a land you control to its owner's hand: Target creature with
//	 power 2 or less can't be blocked this turn."
//
// The power bound is the target clause, judged at announce and again at
// resolution (CR 608.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a3caf864-a9d4-4854-9fc3-408354ed1fe6",
		Name:            "Soratami Mirror-Guard",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, Return a land you control to its owner's hand: Target creature with power 2 or less can't be blocked this turn.",
			Purpose: effects.ForTargets(effects.CantBeBlockedUntilEOT(0, 0, 0)),
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.ReturnAPermanentToHand("a land you control", effects.Land())),
			Targets: effects.TargetCreature("target creature with power 2 or less", effects.PowerLE(2)),
			Effect:  effects.TargetCantBeBlockedThisTurn("Soratami Mirror-Guard"),
		}},
	})
}
