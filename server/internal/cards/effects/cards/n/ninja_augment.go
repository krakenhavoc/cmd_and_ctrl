package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ninja — Creature — Ninja, +1/+0, no mana cost (Unstable, #6479 f154):
//
//	"You may activate this card's augment ability any time you could cast an
//	 instant.
//	 Whenever this creature deals combat damage to a player,
//	 Augment {2}{B} ({2}{B}, Reveal this card from your hand: Combine it
//	 with target host. Augment only as—oh, never mind.)"
//
// An augment card (S7-09, game/augment.go) whose augment ability has no
// sorcery restriction, so it can be activated whenever its controller has
// priority. The combined creature has +1/+0 and "whenever this creature deals
// combat damage to a player" with the host's enters effect.
//
// No simplification.
func init() {
	augment := effects.AugmentAtInstantSpeed("{2}{B}")
	augment.Label = game.AugmentKey + " {2}{B} ({2}{B}, Reveal this card from your hand: Combine it with target host. Augment only as—oh, never mind.)"
	effects.Register(effects.Spec{
		OracleID:       "2a857df5-c3d8-4d95-bb2f-087d8aa6f478",
		Name:           "Ninja",
		Completeness:   effects.CompletenessFull,
		Activated:      []effects.ActivatedAbility{augment},
		AugmentTrigger: effects.F154ThisDealtCombatDamageToAPlayer(),
		AugmentText:    "Whenever this creature deals combat damage to a player,",
	})
}
