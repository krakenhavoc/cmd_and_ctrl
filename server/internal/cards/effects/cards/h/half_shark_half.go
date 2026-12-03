package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Half-Shark, Half- — Creature — Shark, +3/+3, no mana cost (Unstable, #6479
// f154):
//
//	"At the beginning of your upkeep,
//	 Augment {5}{U} ({5}{U}, Reveal this card from your hand: Combine it
//	 with target host. Augment only as a sorcery.)"
//
// An augment card (S7-09, game/augment.go). The combined creature has +3/+3
// and "at the beginning of your upkeep" with the host's enters effect.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "804941b4-86ef-4c3c-9a08-bf3cac231cc1",
		Name:           "Half-Shark, Half-",
		Completeness:   effects.CompletenessFull,
		Activated:      []effects.ActivatedAbility{effects.Augment("{5}{U}")},
		AugmentTrigger: effects.F154AtYourUpkeep(),
		AugmentText:    "At the beginning of your upkeep,",
	})
}
