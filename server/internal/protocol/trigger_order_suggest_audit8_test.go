package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// #7298: Prowess, Exalted and Melee reach the view with only their
// engine label and no printed text, so the pre-sort never read them as
// pumps. The trigaudit8 audit left Tibor and Lumia's "1 damage to each
// creature without flying" before Monastery Swiftspear's Prowess (seed
// 411609, turns 8, 10 and 11): damage stays marked until cleanup (CR
// 514.2), so the +1/+1 must come first to keep a damaged 1/2 alive.
func TestSuggestTriggerOrderKeywordPumpsBeforeDamageToEachCreature(t *testing.T) {
	tibor := [3]string{"Tibor and Lumia — 1 damage to each creature without flying",
		"Whenever you cast a red spell, Tibor and Lumia deals 1 damage to each creature without flying.", "tibor"}
	satchel := [3]string{"Spell Satchel — put a book counter on it (magecraft)",
		"Magecraft — Whenever you cast or copy an instant or sorcery spell, put a book counter on this artifact.", "satchel"}
	pledgemage := [3]string{"Prismari Pledgemage — can attack this turn as though it didn't have defender (magecraft)",
		"Magecraft — Whenever you cast or copy an instant or sorcery spell, this creature can attack this turn as though it didn't have defender.", "pledgemage"}
	swiftspear := [3]string{"Prowess — +1/+1 until end of turn", "", "swiftspear-1"}
	swiftspear2 := [3]string{"Prowess — +1/+1 until end of turn", "", "swiftspear-2"}

	for _, kw := range [][3]string{
		swiftspear,
		{"Exalted — +1/+1 until end of turn", "", "exalted"},
		{"Melee — +1/+1 until end of turn for each opponent attacked", "", "melee"},
	} {
		tr := TriggerTraitsOf(&StackItemView{Label: kw[0], AbilityText: kw[1], SourceCardID: kw[2]}, nil)
		if !tr.Pumps || !tr.PumpsOwnToughness || !tr.RaisesPower {
			t.Errorf("%s: read as %+v, want a toughness pump of its controller's creature", kw[0], tr)
		}
	}

	// Seed 411609 turn 8: the damage, Spell Satchel, Prowess.
	got, sorted, traits := suggestForSources(5, tibor, satchel, swiftspear)
	if !sorted || position(got, 2) > position(got, 0) {
		t.Fatalf("order %v (sorted %v): Prowess must resolve before Tibor and Lumia's damage", got, sorted)
	}
	ordered := make([]TriggerTraits, len(got))
	for i, x := range got {
		ordered[i] = traits[x]
	}
	if why := TriggerOrderSuggestedWhy(ordered, 5); !strings.Contains(why, "pumps of your creatures before damage to each creature") {
		t.Errorf("why %q does not name the rule", why)
	}

	// Seed 411609 turn 10: Prowess, Pledgemage, the damage, Satchel,
	// Prowess. Both Prowess triggers go before the damage.
	got, sorted, _ = suggestForSources(5, swiftspear, pledgemage, tibor, satchel, swiftspear2)
	if !sorted || position(got, 0) > position(got, 2) || position(got, 4) > position(got, 2) {
		t.Errorf("order %v (sorted %v): both Prowess triggers must resolve before the damage", got, sorted)
	}

	// A sweep that spares its own source keeps its place before that
	// source's own Prowess, as it does before a counter on it (#7103).
	sweepSelf := [3]string{"Pyrohemia-like — 1 damage to each other creature",
		"Whenever you cast a noncreature spell, this creature deals 1 damage to each other creature.", "self"}
	selfProwess := [3]string{"Prowess — +1/+1 until end of turn", "", "self"}
	if got, sorted, _ := suggestForSources(20, sweepSelf, selfProwess); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): a sweep that spares the Prowess creature must keep its place", got, sorted)
	}
}

// position is where trigger i resolves in order.
func position(order []int, i int) int {
	for k, x := range order {
		if x == i {
			return k
		}
	}
	return -1
}
