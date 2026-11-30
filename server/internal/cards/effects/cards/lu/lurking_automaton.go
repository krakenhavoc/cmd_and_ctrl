package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lurking Automaton — Artifact Creature — Construct {5}, 0/0 (Conspiracy,
// #5557):
//
//	"Reveal this card as you draft it and note how many cards you've
//	 drafted this draft round, including this card.
//	 This creature enters with X +1/+1 counters on it, where X is the
//	 highest number you noted for cards named Lurking Automaton."
//
// Pyretic Hunter's shape without menace: the draft notes the count
// (internal/draft, #6102, CR 905.2b) and the entry replacement reads the
// highest note (CR 614.1c). Outside a draft nothing was noted and it
// enters as a 0/0 (#5724's blank value).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "412fbf73-a471-42ad-83fe-14f19e4e9595",
		Name:         "Lurking Automaton",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.EntersWithDraftNotedCounters("Lurking Automaton")},
	})
}
