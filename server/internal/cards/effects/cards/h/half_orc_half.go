package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Half-Orc, Half- — Creature — Orc Warrior, +3/+1, no mana cost (Unstable,
// #6479 f154):
//
//	"Trample
//	 At the beginning of each end step, if an opponent was dealt damage this
//	 turn,
//	 Augment {1}{R}{R} ({1}{R}{R}, Reveal this card from your hand: Combine
//	 it with target host. Augment only as a sorcery.)"
//
// An augment card (S7-09, game/augment.go). The combined creature has
// trample, +3/+1 and this trigger condition with the host's enters effect,
// the intervening "if" checked as it triggers and as it resolves (CR 603.4).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7b3b5be0-8bec-43c9-bd61-39fd92e0d705",
		Name:            "Half-Orc, Half-",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Activated:       []effects.ActivatedAbility{effects.Augment("{1}{R}{R}")},
		AugmentTrigger:  effects.F154AtEachEndStepIf(effects.CondF154OpponentWasDealtDamage{}),
		AugmentText:     "At the beginning of each end step, if an opponent was dealt damage this turn,",
	})
}
