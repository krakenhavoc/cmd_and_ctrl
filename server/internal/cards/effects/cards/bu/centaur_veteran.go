package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Centaur Veteran — Creature — Centaur {5}{G}, 3/3 (Torment, S82 gap d001,
// #5612):
//
//	"Trample
//	 {G}, Discard a card: Regenerate this creature."
//
// Viashino Skeleton's regeneration for a discard, with a mana cost of {G}.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "bd4c9726-c7bb-4da4-99e5-e98d174d6a52",
		Name:            "Centaur Veteran",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Activated: []effects.ActivatedAbility{
			effects.S82OldB510RegenerateRow("{G}, Discard a card: Regenerate this creature.",
				effects.Plus(effects.ManaCost("{G}"), effects.DiscardACard())),
		},
	})
}
