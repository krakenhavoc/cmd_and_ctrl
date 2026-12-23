package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// The trig25 audit (82 lockstep games on the precon tables, seeds
// 7525000 + 100 × table + game and 7525010 + 100 × table + game).

// #7474: Mari, the Killing Quill's exiles put hit counters on the cards
// that died, and the "remove a hit counter from a card that player owns in
// exile" her Rogues get can take one of them. From one combat damage step
// the exiles go first: the removal is a "may" and each exile only adds a
// card it can take from (seed 7525301, turn 17, where the removal resolved
// before three exiles of that player's creatures). Etrata, the Silencer's
// exile with a hit counter goes before it too.
func TestSuggestTriggerOrderAHitCounterBeforeItsRemoval(t *testing.T) {
	exile := [2]string{"Mari, the Killing Quill — exile it with a hit counter on it",
		"Whenever a creature an opponent controls dies, exile it with a hit counter on it."}
	remove := [2]string{"Mari, the Killing Quill — remove a hit counter, draw a card and create two Treasures",
		"Whenever this creature deals combat damage to a player, you may remove a hit counter from a card that player owns in exile. If you do, draw a card and create two Treasure tokens."}
	etrata := [2]string{"Etrata, the Silencer — exile target creature that player controls and put a hit counter on that card",
		"Whenever Etrata deals combat damage to a player, exile target creature that player controls and put a hit counter on that card. That player loses the game if they own three or more exiled cards with hit counters on them. Etrata's owner shuffles Etrata into their library."}

	if tr := traitsOf(exile); !tr.MakesHitCounter || tr.SpendsHitCounter {
		t.Errorf("Mari's exile: makes %v spends %v, want a maker", tr.MakesHitCounter, tr.SpendsHitCounter)
	}
	if tr := traitsOf(remove); tr.MakesHitCounter || !tr.SpendsHitCounter {
		t.Errorf("the removal: makes %v spends %v, want a spender", tr.MakesHitCounter, tr.SpendsHitCounter)
	}
	if tr := traitsOf(etrata); !tr.MakesHitCounter {
		t.Error("Etrata's exile is not read as a hit counter")
	}

	// As the game collected them: the removal resolved first.
	got, sorted := suggestFor(40, remove, exile, exile, exile)
	if !sorted || len(got) != 4 || got[3] != 0 {
		t.Fatalf("order %v (sorted %v): the removal must resolve after the exiles", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(exile), traitsOf(remove)}, 40); !strings.Contains(why, "a hit counter before what removes one") {
		t.Errorf("why %q does not name the rule", why)
	}
	if got, sorted := suggestFor(40, exile, remove); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): the exile was first and must stay first", got, sorted)
	}
	if got, sorted := suggestFor(40, remove, etrata); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): Etrata's exile must resolve before the removal", got, sorted)
	}
}
