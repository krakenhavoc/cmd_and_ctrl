package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Face of Fear — Creature — Horror {5}{B}, 3/4 (Odyssey, S82 gap batch d014,
// #5613):
//
//	"{2}{B}, Discard a card: This creature gains fear until end of turn. (It
//	 can't be blocked except by artifact creatures and/or black creatures.)"
//
// A discard-and-mana cost (paid on activation, CR 602.2b) for a keyword until
// end of turn on the creature itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "605787fe-64e9-4de8-974a-473277b0ba2e",
		Name:         "Face of Fear",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.OldD014DiscardForKeywordRow("Face of Fear", "{2}{B}", "fear")},
	})
}
