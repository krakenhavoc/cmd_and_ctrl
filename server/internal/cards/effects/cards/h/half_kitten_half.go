package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Half-Kitten, Half- — Creature — Cat, +1/+2, no mana cost (Unstable, #6479
// f154):
//
//	"Whenever you're dealt damage,
//	 Augment {2}{W} ({2}{W}, Reveal this card from your hand: Combine it
//	 with target host. Augment only as a sorcery.)"
//
// An augment card (S7-09, game/augment.go). The combined creature has +1/+2
// and "whenever you're dealt damage" with the host's enters effect: once for
// each damage event, as Blood Hound's is.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "d7e6fdc7-5c08-4832-9cf9-4e697db7eb4a",
		Name:           "Half-Kitten, Half-",
		Completeness:   effects.CompletenessFull,
		Activated:      []effects.ActivatedAbility{effects.Augment("{2}{W}")},
		AugmentTrigger: effects.F154YoureDealtDamage(),
		AugmentText:    "Whenever you're dealt damage,",
	})
}
