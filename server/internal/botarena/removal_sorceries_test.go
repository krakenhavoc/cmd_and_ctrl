package botarena

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// removal_sorceries_test.go is #6662: the targeted removal sorceries of
// the arena's decks declare that they remove (ADR 0142's AnswerRemove).
//
// The heuristic reads a pick of its own permanent as a pump or a
// protection unless the spell's statement declares "remove"
// (own_removal.go, #6566). Damn declared nothing for its single-target
// half, so with no opposing creature on the table the bot destroyed its
// own Consecrated Sphinx. Instants are held to a declaration by the
// real-dump answers ratchet (#2877); sorceries are not, and these seven
// were the ones in the curated, wide and precon decks that destroy or
// exile a target and declared nothing (an audit over the work/s82-cards
// dump, 2026-12-18).
var removalSorceries = map[string]string{
	"Ashes to Ashes":   "mono-black-aristocrats",
	"Damn":             "esper-control",
	"Decimate":         "blc-animated-army",
	"Dismantling Wave": "mkc-blame-game",
	"Feed the Swarm":   "esper-control",
	"Vandalblast":      "mono-red-aggro",
	"Vindicate":        "orzhov-aristocrats",
}

func TestArenaRemovalSorceriesDeclareRemove(t *testing.T) {
	all := append(append(append([]decks.Deck(nil), decks.All()...), wideDecks...), preconDecks...)
	found := map[string]bool{}
	for _, d := range all {
		for _, c := range d.WithCompanion() {
			s, ok := effects.Lookup(c.OracleID)
			if !ok {
				continue
			}
			deck, want := removalSorceries[s.Name]
			if !want || found[s.Name] {
				continue
			}
			if d.ID != deck {
				continue
			}
			found[s.Name] = true
			if !s.Purpose.Answers.Has(game.AnswerRemove) {
				t.Errorf("%s (%s) declares %v on its own cast; want AnswerRemove", s.Name, deck, s.Purpose.Answers)
			}
		}
	}
	for name, deck := range removalSorceries {
		if !found[name] {
			t.Errorf("%s is no longer in %s; update the list", name, deck)
		}
	}
}
