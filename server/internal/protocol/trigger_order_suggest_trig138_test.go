package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// trigger_order_suggest_trig138_test.go — trig138 (#9904): Astonishing
// Spider-Man draws "a card for each card you've discarded this turn", so
// any discard of its controller's own goes before it. Before, no trait read
// that count, and with Amber Gristle O'Maul beside it (both "you may discard
// your hand") the suggestion kept the harvest order: Spider-Man first drew
// one card where Amber first gave nine.

var (
	trig138SpiderMan = [2]string{"Astonishing Spider-Man — you may discard your hand; if you do, draw a card for each card you've discarded this turn",
		"Whenever Astonishing Spider-Man attacks, you may discard your hand. If you do, draw a card for each card you've discarded this turn."}
	trig138Amber = [2]string{"Amber Gristle O'Maul — you may discard your hand; if you do, draw a card for each player being attacked",
		"Whenever Amber Gristle O'Maul attacks, you may discard your hand. If you do, draw a card for each player being attacked."}
	trig138Loot = [2]string{"Looter Probe — draw a card, then discard a card",
		"Whenever this creature attacks, draw a card, then discard a card."}
	trig138OppDiscard = [2]string{"Opponent Probe — each opponent discards a card",
		"Whenever this creature attacks, each opponent discards a card."}
)

func TestSuggestTriggerOrderDiscardsBeforeACountOfCardsDiscardedThisTurn(t *testing.T) {
	const rule = "your discards before what counts the cards you've discarded this turn"
	for _, tc := range []struct {
		name    string
		discard [2]string
	}{
		{"Amber Gristle O'Maul", trig138Amber},
		{"a loot", trig138Loot},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, batch := range [][][2]string{{trig138SpiderMan, tc.discard}, {tc.discard, trig138SpiderMan}} {
				got, _ := suggestFor(30, batch...)
				want := []int{1, 0}
				if batch[0] == tc.discard {
					want = []int{0, 1}
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("batch %q first: order %v, want the discard first (%v)", batch[0][0], got, want)
				}
			}
			traits := []TriggerTraits{TriggerTraitsOf(&StackItemView{Label: tc.discard[0], AbilityText: tc.discard[1]}, nil),
				TriggerTraitsOf(&StackItemView{Label: trig138SpiderMan[0], AbilityText: trig138SpiderMan[1]}, nil)}
			if why := TriggerOrderSuggestedWhy(traits, 30); !strings.Contains(why, rule) {
				t.Errorf("why %q, want it to name %q", why, rule)
			}
		})
	}
}

// The count is the controller's own: an opponent's discard adds nothing to
// it, so it gets no precedence from the rule.
func TestDiscardedThisTurnRuleNeedsYourOwnDiscard(t *testing.T) {
	a := TriggerTraitsOf(&StackItemView{Label: trig138OppDiscard[0], AbilityText: trig138OppDiscard[1]}, nil)
	b := TriggerTraitsOf(&StackItemView{Label: trig138SpiderMan[0], AbilityText: trig138SpiderMan[1]}, nil)
	if !b.CountsDiscardedThisTurn {
		t.Fatal("Spider-Man's trigger does not read as counting the cards discarded this turn")
	}
	for _, r := range triggerOrderRules {
		if strings.HasPrefix(r.why, "your discards before what counts") && r.weight(a, b, 30) != 0 {
			t.Errorf("an opponent's discard was weighed before Spider-Man")
		}
	}
}
