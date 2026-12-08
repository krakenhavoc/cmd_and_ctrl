package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lupine Harbingers — Creature — Wolf {3}{G}, 4/4 (Alchemy: Innistrad, S82
// GAP9 h026, seam S9-15, #6479):
//
//	"Trample, haste
//	 Lupine Harbingers enters the battlefield with X +1/+1 counters on it,
//	 where X is the number of turns you've begun since it was foretold.
//	 Foretell {4}{G}{G}"
//
// Foretell is the shared special action (CR 702.143). The foretell exile
// stamps its owner's turn count on the card (Card.ForetoldOnTurnsBegun),
// the cast copies it onto the spell with StackItem.Foretold, and the
// printed "enters with" clause (CR 614.1c) counts the turns its controller
// has begun since, as it enters: cast on the next turn, one counter. A
// Lupine Harbingers that was not foretold, or that enters without being
// cast, gets none (X is 0).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a0494d84-06c8-4a79-a9bc-ff4e16bbc68e",
		Name:            "Lupine Harbingers",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample", "haste"},
		SpecialActions:  []game.SpecialAction{effects.Foretell("{4}{G}{G}")},
		EntersWithCountersFromCast: []game.EntryCountersFromCast{{
			Kind:  game.CounterPlusOne,
			Count: func(c game.CastCounts) int { return c.TurnsBegunSinceForetold },
		}},
	})
}
