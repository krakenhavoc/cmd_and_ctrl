package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Monkey- — Creature — Monkey, +2/+2, no mana cost (Unstable, #6479 f154):
//
//	"Whenever a nontoken creature you control dies,
//	 Augment {2}{G} ({2}{G}, Reveal this card from your hand: Combine it
//	 with target host. Augment only as a sorcery.)"
//
// An augment card (S7-09, game/augment.go). The combined creature has +2/+2
// and "whenever a nontoken creature you control dies" (itself included) with
// the host's enters effect.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "8937f17f-f052-416a-b5d4-b91b9f0793c9",
		Name:           "Monkey-",
		Completeness:   effects.CompletenessFull,
		Activated:      []effects.ActivatedAbility{effects.Augment("{2}{G}")},
		AugmentTrigger: effects.AugmentWhen([]game.EventKind{game.EventLTB}, effects.F154NontokenCreatureYouControlDied),
		AugmentText:    "Whenever a nontoken creature you control dies,",
	})
}
