package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Primoc Escapee — Creature — Bird Beast {6}{U}, 4/4 (Legions, S82 OLD gap batch
// d036, #5609):
//
//	"Flying
//	 Cycling {2} ({2}, Discard this card: Draw a card.)"
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "28a1e053-eb14-4fbf-afd1-bfb6117a839a",
		Name:            "Primoc Escapee",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated:       []effects.ActivatedAbility{effects.Cycling("{2}")},
	})
}
