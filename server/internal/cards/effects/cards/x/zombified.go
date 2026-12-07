package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Zombified — Creature — Zombie, +2/+2, no mana cost (Unstable, GAP8 seam
// S8-24, #6479):
//
//	"{4}{B}: Combine this card from your graveyard with target host.
//	 {2}{B}, Exile a creature card from your graveyard:
//	 Augment {4}{B} ({4}{B}, Reveal this card from your hand: Combine it
//	 with target host. Augment only as a sorcery.)"
//
// An augment card whose incomplete ability is an activated one (S8-24,
// game/augment.go): combined with a host, the creature has +2/+2, is a
// Zombie too, and has "{2}{B}, Exile a creature card from your graveyard:
// [the host's enters effect]". The first ability works only from the
// graveyard and at instant speed (no timing is printed): as it resolves,
// the card is combined with the host if it is still in that graveyard and
// the host is still a legal target, exactly as augment combines from the
// hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "54250eb8-6e77-437e-b8af-94690352c8d9",
		Name:         "Zombified",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			effects.CombineFromGraveyard("{4}{B}"),
			effects.Augment("{4}{B}"),
		},
		AugmentActivated: &effects.ActivatedAbility{
			Cost: effects.Plus(effects.ManaCost("{2}{B}"), effects.ExileFromGraveyard(1, "a creature card", effects.IsCreatureCard)),
		},
		AugmentText: "{2}{B}, Exile a creature card from your graveyard:",
	})
}
