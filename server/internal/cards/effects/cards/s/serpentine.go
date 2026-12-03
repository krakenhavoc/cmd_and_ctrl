package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Serpentine — Creature — Wurm, +3/+3, no mana cost (Unstable, #6479
// f152):
//
//	"Landfall — Whenever a land you control enters,
//	 Augment {2}{G} ({2}{G}, Reveal this card from your hand: Combine it
//	 with target host. Augment only as a sorcery.)"
//
// An augment card (S7-09, game/augment.go). The combined creature has
// +3/+3 and landfall with the host's enters effect.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "b9d47d00-70ac-4cac-b087-e0f4d8fe6c77",
		Name:           "Serpentine",
		Completeness:   effects.CompletenessFull,
		Activated:      []effects.ActivatedAbility{effects.Augment("{2}{G}")},
		AugmentTrigger: effects.AugmentWhen([]game.EventKind{game.EventETB}, effects.LandEnteredUnderYourControl),
		AugmentText:    "Landfall — Whenever a land you control enters,",
	})
}
