package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bat- — Creature — Bat, +1/+1, no mana cost (Unstable, #6479 f152):
//
//	"Flying
//	 At the beginning of each end step, if an opponent lost 3 or more life
//	 this turn,
//	 Augment {1}{B} ({1}{B}, Reveal this card from your hand: Combine it
//	 with target host. Augment only as a sorcery.)"
//
// An augment card (S7-09, game/augment.go): it is never cast (it has no
// mana cost); it is combined with a host from the hand. The combined
// creature has flying, +1/+1, and this trigger condition with the host's
// enters effect, the intervening "if" checked as it triggers and as it
// resolves (CR 603.4).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e2225848-bfde-4921-b47f-b93da10140a9",
		Name:            "Bat-",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated:       []effects.ActivatedAbility{effects.Augment("{1}{B}")},
		AugmentTrigger:  effects.AugmentAtEachEndStepIfAnOpponentLost(3),
		AugmentText:     "At the beginning of each end step, if an opponent lost 3 or more life this turn,",
	})
}
