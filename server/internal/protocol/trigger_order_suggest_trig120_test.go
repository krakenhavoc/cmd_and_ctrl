package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// trigger_order_suggest_trig120_test.go — #9312: a draw beside Thought
// Lash's cumulative upkeep. Declined, Lash's "that player exiles all
// cards from their library" goes on the stack above the draw, which then
// finds an empty library (CR 704.5b). The draw goes first from either
// harvest order.

var (
	t120LashUpkeep = [2]string{"Thought Lash — cumulative upkeep: exile the top card of your library",
		"Cumulative upkeep—Exile the top card of your library. (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)"}
	t120LashDecline = "When a player doesn't pay this enchantment's cumulative upkeep, that player exiles all cards from their library."
	t120Arena       = [2]string{"Phyrexian Arena — draw a card, lose 1 life",
		"At the beginning of your upkeep, you draw a card and you lose 1 life."}
)

func t120Traits(trigs ...[2]string) []TriggerTraits {
	out := make([]TriggerTraits, len(trigs))
	for i, tr := range trigs {
		out[i] = traitsOf(tr)
		if tr == t120LashUpkeep {
			out[i].DeclineEmptiesLibrary = DeclineEmptiesLibrary(tr[0]+" "+tr[1], []string{t120LashDecline})
		}
	}
	return out
}

func TestDeclineEmptiesLibraryReadsThoughtLashsPrintedText(t *testing.T) {
	if !DeclineEmptiesLibrary(t120LashUpkeep[0]+" "+t120LashUpkeep[1], []string{t120LashDecline}) {
		t.Error("Thought Lash's printed decline row is not read")
	}
	// Without printed text, the row's label.
	if !DeclineEmptiesLibrary(t120LashUpkeep[0], []string{"Thought Lash — that player exiles all cards from their library"}) {
		t.Error("Thought Lash's decline row label is not read")
	}
	// Mystic Remora's upkeep has no such row, and a row that empties the
	// library on another event is not a decline.
	remora := "Mystic Remora — cumulative upkeep {1}"
	if DeclineEmptiesLibrary(remora, []string{"Mystic Remora — that player may pay {4}; if they don't, you draw a card"}) {
		t.Error("Mystic Remora reads as emptying the library")
	}
	if DeclineEmptiesLibrary(t120LashUpkeep[0], []string{"When this enchantment enters, each player exiles all cards from their library."}) {
		t.Error("an enters row reads as a decline")
	}
	if DeclineEmptiesLibrary(t120Arena[0], []string{t120LashDecline}) {
		t.Error("a row that is not a cumulative upkeep reads as one")
	}
}

func TestSuggestTriggerOrderDrawBeforeThoughtLashsUpkeep(t *testing.T) {
	for _, c := range []struct {
		name string
		draw [2]string
	}{
		{"Phyrexian Arena", t120Arena},
		{"Bottled Cloister", [2]string{"Bottled Cloister — return all cards exiled with this artifact to their owner's hand and draw a card",
			"At the beginning of your upkeep, return all cards exiled with this artifact to their owner's hand and you draw a card."}},
		{"a loot", [2]string{"Merfolk Looter — draw a card, then discard a card", "Whenever this creature deals combat damage to a player, draw a card, then discard a card."}},
	} {
		got, sorted := SuggestTriggerOrder(t120Traits(t120LashUpkeep, c.draw), 20)
		if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the draw first", c.name, got, sorted)
		}
		if got, sorted := SuggestTriggerOrder(t120Traits(c.draw, t120LashUpkeep), 20); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: order %v (sorted %v), the draw was first and must stay first", c.name, got, sorted)
		}
	}
	if why := TriggerOrderSuggestedWhy(t120Traits(t120Arena, t120LashUpkeep), 20); !strings.Contains(why, "a draw before a cumulative upkeep whose decline empties the library") {
		t.Errorf("why %q does not name the rule", why)
	}
	// Without the decline row (another exile-a-card upkeep), no rule.
	plain := traitsOf(t120LashUpkeep)
	if got, sorted := SuggestTriggerOrder([]TriggerTraits{plain, traitsOf(t120Arena)}, 20); sorted {
		t.Errorf("order %v: an upkeep that only exiles its top card was reordered", got)
	}
}
