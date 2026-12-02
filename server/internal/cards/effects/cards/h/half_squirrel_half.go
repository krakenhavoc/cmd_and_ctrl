package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Half-Squirrel, Half- — Creature — Squirrel, -1/-0, no mana cost
// (Unstable, #6479 f152):
//
//	"Whenever a nontoken creature enters,
//	 Augment {G} ({G}, Reveal this card from your hand: Combine it with
//	 target host. Augment only as a sorcery.)"
//
// An augment card (S7-09, game/augment.go). The combined creature has
// -1/-0 and "whenever a nontoken creature enters" (any player's) with
// the host's enters effect.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "50a6c19d-7ec7-4e19-8ac5-d0ca09a998e5",
		Name:           "Half-Squirrel, Half-",
		Completeness:   effects.CompletenessFull,
		Activated:      []effects.ActivatedAbility{effects.Augment("{G}")},
		AugmentTrigger: effects.AugmentWhen([]game.EventKind{game.EventETB}, effects.ANontokenCreatureEntered),
		AugmentText:    "Whenever a nontoken creature enters,",
	})
}
