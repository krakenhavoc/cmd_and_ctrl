package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Steam-Powered — Artifact Creature — Construct, +0/+4, no mana cost
// (Unstable, GAP8 seam S8-24, #6479):
//
//	"{5}:
//	 Augment {4} ({4}, Reveal this card from your hand: Combine it with
//	 target host. Augment only as a sorcery.)"
//
// An augment card whose incomplete ability is an activated one (S8-24,
// game/augment.go). Combined with a host, the creature has +0/+4, is an
// artifact Construct too, and has "{5}: [the host's enters effect]" in
// place of the host's enters ability, an activated ability with the host
// row's targets, activated at instant speed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "7ddc0b0a-75f6-413c-8bcc-c7a1bccb1c2f",
		Name:             "Steam-Powered",
		Completeness:     effects.CompletenessFull,
		Activated:        []effects.ActivatedAbility{effects.Augment("{4}")},
		AugmentActivated: &effects.ActivatedAbility{Cost: effects.ManaCost("{5}")},
		AugmentText:      "{5}:",
	})
}
