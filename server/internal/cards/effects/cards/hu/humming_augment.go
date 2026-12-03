package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Humming- — Creature — Bird, +2/+3, no mana cost (Unstable, #6479 f152):
//
//	"Flying
//	 Whenever you attack with two or more creatures,
//	 Augment {3}{W} ({3}{W}, Reveal this card from your hand: Combine it
//	 with target host. Augment only as a sorcery.)"
//
// An augment card (S7-09, game/augment.go). The combined creature has
// flying, +2/+3, and "whenever you attack with two or more creatures"
// with the host's enters effect: once per declaration of attackers.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "05c348e3-79f2-4193-863b-a64577839a97",
		Name:            "Humming-",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated:       []effects.ActivatedAbility{effects.Augment("{3}{W}")},
		AugmentTrigger:  effects.AugmentWhenYouAttackWithTwoOrMore(),
		AugmentText:     "Whenever you attack with two or more creatures,",
	})
}
