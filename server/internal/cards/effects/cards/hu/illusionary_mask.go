package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Illusionary Mask — Artifact {2} (Limited Edition Alpha, S82 OLD b900, #5642):
//
//	"{X}: You may choose a creature card in your hand whose mana cost could be
//	 paid by some amount of, or all of, the mana you spent on {X}. If you do,
//	 you may cast that card face down as a 2/2 creature spell without paying
//	 its mana cost. If the creature that spell becomes as it resolves has not
//	 been turned face up and would assign or deal damage, be dealt damage, or
//	 become tapped, instead it's turned face up and assigns or deals damage, is
//	 dealt damage, or becomes tapped. Activate only as a sorcery."
//
// The #6219 seam: MaskCandidatesForEffect and OfferMaskCastForEffect (see
// "Illusionary Mask" in docs/adding-cards.md). The sorcery timing is the
// ability's own.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "05ac866d-0405-4d25-986a-c10fcfc097e6",
		Name:         "Illusionary Mask",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:        "{X}: You may choose a creature card in your hand whose mana cost could be paid by some amount of, or all of, the mana you spent on {X}. If you do, you may cast that card face down as a 2/2 creature spell without paying its mana cost. Activate only as a sorcery.",
			Cost:         effects.ManaCost("{X}"),
			SorcerySpeed: true,
			Effect:       effects.IllusionaryMaskResolve,
		}},
	})
}
