package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// trigger_order_suggest_audit5_test.go: batches from the trigaudit5
// audit (4-seat drafts from a cube of every Full nonland catalog card,
// and precon tables of two decks from each of two sets, seeds 280000 +
// 100 × table + game).

// #7250: Valkyrie's Call returns the creature that died to the
// battlefield. Sally Pride's "+1/+1 counter on each creature you control"
// resolving first misses it, as it misses a token made after it (seed
// 281610, turn 9, cube table E10: the counter went first). "With a +1/+1
// counter on it" puts a counter on the returned card; it reads none.
func TestSuggestTriggerOrderReturnedCreatureBeforeWhatCountsTheBoard(t *testing.T) {
	sally := [2]string{"Sally Pride — put a +1/+1 counter on each creature you control",
		"Whenever Sally Pride attacks, put a +1/+1 counter on each creature you control."}
	call := [2]string{"Valkyrie's Call — return it with a +1/+1 counter, with flying and as an Angel too",
		"Whenever a nontoken, non-Angel creature you control dies, return that card to the battlefield under its owner's control with a +1/+1 counter on it. It has flying and is an Angel in addition to its other types."}
	if tr := traitsOf(call); !tr.MakesCreatures || tr.ReadsCounters {
		t.Errorf("Valkyrie's Call read as creature maker %v, counter reader %v; want true, false", tr.MakesCreatures, tr.ReadsCounters)
	}
	got, sorted := suggestFor(18, sally, call)
	if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Fatalf("order %v (sorted %v): the return must resolve before Sally Pride's counters", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(call), traitsOf(sally)}, 18); !strings.Contains(why, "tokens before what counts them") {
		t.Errorf("why %q does not name the rule", why)
	}
	if got, sorted := suggestFor(18, call, sally); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): the return was first and must stay first", got, sorted)
	}

	// A reanimation of a creature card is a new body for a team pump too.
	artisan := [2]string{"Artisan of Kozilek — return target creature card from your graveyard to the battlefield",
		"When you cast this spell, you may return target creature card from your graveyard to the battlefield."}
	alin := [2]string{"Syr Alin, the Lion's Claw — other creatures you control get +1/+1 until end of turn",
		"Whenever Syr Alin attacks, other creatures you control get +1/+1 until end of turn."}
	if got, sorted := suggestFor(20, alin, artisan); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): the reanimation must resolve before the team pump", got, sorted)
	}

	// A return of a land, or of a card to its owner's hand, makes no
	// creature.
	for _, tr := range [][2]string{
		{"Golgari Rot Farm — return a land you control", "When this land enters, return a land you control to its owner's hand."},
		{"Riddlemaster Sphinx — return target creature an opponent controls to its owner's hand",
			"When this creature enters, you may return target creature an opponent controls to its owner's hand."},
		{"Brought Back — return them to the battlefield tapped",
			"Choose up to two target permanent cards in your graveyard that were put there from the battlefield this turn. Return them to the battlefield tapped."},
	} {
		if traitsOf(tr).MakesCreatures {
			t.Errorf("%q read as a creature maker", tr[0])
		}
	}
	// "Each creature you control with a +1/+1 counter on it" still reads
	// counters.
	reader := [2]string{"Inspiring Call — draw a card for each creature you control with a +1/+1 counter on it",
		"Draw a card for each creature you control with a +1/+1 counter on it."}
	if !traitsOf(reader).ReadsCounters {
		t.Errorf("a count of creatures with a +1/+1 counter no longer reads counters")
	}
}
