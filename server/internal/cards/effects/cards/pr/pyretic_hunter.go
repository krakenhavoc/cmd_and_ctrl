package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pyretic Hunter — Creature — Elemental Cat {4}{R}, 0/0 (Conspiracy: Take
// the Crown, #5540):
//
//	"Reveal this card as you draft it and note how many cards you've
//	 drafted this draft round, including this card.
//	 Menace
//	 This creature enters with X +1/+1 counters on it, where X is the
//	 highest number you noted for cards named Pyretic Hunter."
//
// The draft-time line is carried out by C2's draft (internal/draft,
// #6102), which reveals the card and notes the count; the note comes to
// the table with the drafted deck (CR 905.2b). The entry replacement
// reads the highest such note (EntersWithDraftNotedCounters, CR 614.1c).
// A deck that was not drafted noted nothing, so outside a draft the
// Hunter enters with no counters and dies as a 0/0 (CR 704.5f): the
// draft-dependent text is blank there, as ante text is (#5724).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6ea507d3-2b8d-4f08-824c-0de0ae214da5",
		Name:            "Pyretic Hunter",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Replacements:    []game.ReplacementEffect{effects.EntersWithDraftNotedCounters("Pyretic Hunter")},
	})
}
