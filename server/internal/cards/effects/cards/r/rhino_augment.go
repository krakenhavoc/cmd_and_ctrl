package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rhino- — Creature — Rhino, +1/+4, no mana cost (Unstable, #6479 f155):
//
//	"Whenever this creature blocks,
//	 Augment {3}{W} ({3}{W}, Reveal this card from your hand: Combine it
//	 with target host. Augment only as a sorcery.)"
//
// An augment card (S7-09, game/augment.go). The combined creature has +1/+4
// and "whenever this creature blocks" with the host's enters effect: once
// however many attackers it blocks (CR 509.3a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "7c5c5b63-deb7-4111-a0ab-bbc0ee12dee3",
		Name:           "Rhino-",
		Completeness:   effects.CompletenessFull,
		Activated:      []effects.ActivatedAbility{effects.Augment("{3}{W}")},
		AugmentTrigger: effects.AugmentWhen([]game.EventKind{game.EventBlock}, effects.F155ThisBlocked),
		AugmentText:    "Whenever this creature blocks,",
	})
}
