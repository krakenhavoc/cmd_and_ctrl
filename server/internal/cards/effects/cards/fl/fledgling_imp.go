package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fledgling Imp — Creature — Imp {2}{B}, 2/2 (Odyssey, S82 gap batch d014,
// #5613):
//
//	"{B}, Discard a card: This creature gains flying until end of turn."
//
// Face of Fear's discard-for-a-keyword row with flying.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e7eaffd5-bdaf-4f72-9c88-8196b3411894",
		Name:         "Fledgling Imp",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.OldD014DiscardForKeywordRow("Fledgling Imp", "{B}", "flying")},
	})
}
