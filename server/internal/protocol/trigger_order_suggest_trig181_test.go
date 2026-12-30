package protocol

import (
	"reflect"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_suggest_trig181_test.go — #9312: a draw beside Thought
// Lash's cumulative upkeep. Declined, Lash's "that player exiles all
// cards from their library" goes on the stack above the draw, which then
// finds an empty library (CR 704.5b). The draw goes first from either
// harvest order. The fact is declared on the upkeep row
// (Purpose.DeclineEmptiesLibrary), not read from its text.

var (
	t181LashUpkeep = [2]string{"Thought Lash — cumulative upkeep: exile the top card of your library",
		"Cumulative upkeep—Exile the top card of your library. (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)"}
	t181Arena = [2]string{"Phyrexian Arena — draw a card, lose 1 life",
		"At the beginning of your upkeep, you draw a card and you lose 1 life."}
)

func t181Traits(trigs ...[2]string) []TriggerTraits {
	out := make([]TriggerTraits, len(trigs))
	for i, tr := range trigs {
		var pu *PurposeView
		if tr == t181LashUpkeep {
			pu = viewOfPurpose(game.Purpose{DeclineEmptiesLibrary: true})
		}
		out[i] = TriggerTraitsOf(&StackItemView{Label: tr[0], AbilityText: tr[1]}, pu)
	}
	return out
}

func TestDeclineEmptiesLibraryIsReadFromThePurpose(t *testing.T) {
	pv := viewOfPurpose(game.Purpose{DeclineEmptiesLibrary: true})
	if pv == nil || !pv.DeclineEmptiesLibrary {
		t.Fatalf("view %+v drops DeclineEmptiesLibrary", pv)
	}
	if pv.Priced() {
		t.Error("a purpose that declares only DeclineEmptiesLibrary is priced")
	}
	if !t181Traits(t181LashUpkeep)[0].DeclineEmptiesLibrary {
		t.Error("the trait is not read from the declared purpose")
	}
	// The same text without the declaration: no trait (no text is read).
	if traitsOf(t181LashUpkeep).DeclineEmptiesLibrary {
		t.Error("the trait is read from the row's text")
	}
}

func TestSuggestTriggerOrderDrawBeforeThoughtLashsUpkeep(t *testing.T) {
	for _, c := range []struct {
		name string
		draw [2]string
	}{
		{"Phyrexian Arena", t181Arena},
		{"Bottled Cloister", [2]string{"Bottled Cloister — return all cards exiled with this artifact to their owner's hand and draw a card",
			"At the beginning of your upkeep, return all cards exiled with this artifact to their owner's hand and you draw a card."}},
		{"a loot", [2]string{"Merfolk Looter — draw a card, then discard a card", "Whenever this creature deals combat damage to a player, draw a card, then discard a card."}},
	} {
		got, sorted := SuggestTriggerOrder(t181Traits(t181LashUpkeep, c.draw), 20)
		if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the draw first", c.name, got, sorted)
		}
		if got, sorted := SuggestTriggerOrder(t181Traits(c.draw, t181LashUpkeep), 20); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: order %v (sorted %v), the draw was first and must stay first", c.name, got, sorted)
		}
	}
	if why := TriggerOrderSuggestedWhy(t181Traits(t181Arena, t181LashUpkeep), 20); !strings.Contains(why, "a draw before a cumulative upkeep whose decline empties the library") {
		t.Errorf("why %q does not name the rule", why)
	}
	// Without the declaration (another exile-a-card upkeep), no rule.
	if got, sorted := SuggestTriggerOrder([]TriggerTraits{traitsOf(t181LashUpkeep), traitsOf(t181Arena)}, 20); sorted {
		t.Errorf("order %v: an upkeep that only exiles its top card was reordered", got)
	}
}
