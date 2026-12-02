package effects

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d031_helpers.go — S82 gap batch d031 (#5609). Append-only.

// AmplifyAnyOf is "Amplify N" (CR 702.38a) over cards of any of several creature
// types: Aven Warhawk's "for each Bird and/or Soldier card you reveal". Amplify
// is the one-type case. The card text is "you may reveal any number of cards
// from your hand that share a creature type with it", so each revealed card
// counts once however many of the types it has (CR 702.38a: a counter per card
// revealed).
//
// It is an entry replacement with a card choice (EntryCardChoice, the shape of
// a reveal-land and of Devour), whose Then puts the counters on the ENTRY
// (ev.AddCounterAtETB), so they are on the creature as it arrives (CR 614.1c,
// 614.12) and Doubling Season and Hardened Scales see them. The cards are only
// revealed (CR 701.20b): they stay in hand. The entering creature is never a
// candidate (CR 614.13a). The match reads a card in a hand, where only printed
// characteristics exist, and a changeling card counts for every creature type.
// Declining reveals nothing and the creature enters with no counters.
func AmplifyAnyOf(name string, n int, creatureTypes ...string) game.ReplacementEffect {
	words := strings.Join(creatureTypes, " and/or ")
	r := entersOnlyIf(name,
		fmt.Sprintf("%s — amplify %d: reveal any number of %s cards from your hand as it enters.", name, n, words),
		&game.EntryCardChoice{
			Action: game.EntryCardReveal,
			Matches: func(c game.Card) bool {
				for _, t := range creatureTypes {
					if c.HasSubtypeWord(t) {
						return true
					}
				}
				return false
			},
			Min: 0,
			// "Any number": the engine clamps the ceiling to the cards on offer.
			Max: 1 << 10,
			Then: func(_ *game.Game, ev *game.ReplacementEvent, picked []uuid.UUID) error {
				if len(picked) > 0 {
					ev.AddCounterAtETB(game.CounterPlusOne, n*len(picked))
				}
				return nil
			},
		})
	// Declining is not a graveyard trip: the creature enters either way.
	r.Replace = nil
	r.RowLabel = fmt.Sprintf("Amplify %d: you may reveal any number of %s cards from your hand as it enters; it enters with %d +1/+1 counters on it for each.", n, words, n)
	return r
}
