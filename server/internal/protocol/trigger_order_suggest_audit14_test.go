package protocol

import (
	"reflect"
	"testing"
)

// The trigaudit14 audit (lockstep games on feat/trigaudit13-2, seeds
// 760000 and 770000 + 100 × table + game).

// #7402: Mobilize's "sacrifice the Warriors" was moved before Muster the
// Departed's "Morbid — At the beginning of your end step, if a creature
// died this turn, populate" (seed 770502, turn 16), as removal before a
// count of deaths. Morbid is an intervening "if" (CR 603.4): it was true
// when Muster triggered, and no death undoes it. With the sacrifice first
// the Warriors are gone and the populate can't copy one.
func TestSuggestTriggerOrderMorbidIsNoCountOfDeaths(t *testing.T) {
	muster := [2]string{"Muster the Departed — morbid, populate",
		"Morbid — At the beginning of your end step, if a creature died this turn, populate. (Create a token that's a copy of a creature token you control.)"}
	mobilize := [2]string{"Mobilize — sacrifice the Warriors", ""}
	if tr := traitsOf(muster); tr.CountsDeaths {
		t.Errorf("Muster the Departed reads as a count of deaths: %+v", tr)
	}
	if got, sorted := suggestFor(5, muster, mobilize); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("Muster the Departed, then Mobilize: reordered to %v (sorted %v)", got, sorted)
	}
	// The same intervening "if" without an ability word.
	plain := [2]string{"A plain intervening check — draw a card", "At the beginning of your end step, if a creature died this turn, draw a card."}
	if traitsOf(plain).CountsDeaths {
		t.Errorf("an intervening death check reads as a count of deaths")
	}
	// What still counts deaths: a number of them, a condition the effect
	// checks as it resolves, and a negative condition a death can break.
	for _, tc := range [][2]string{
		{"Vile Redeemer — you may pay {C}; if you do, create an Eldrazi Scion for each nontoken creature that died under your control this turn",
			"At the beginning of your end step, you may pay {C}. If you do, create a 1/1 colorless Eldrazi Scion creature token for each nontoken creature that died under your control this turn."},
		{"An effect-side check — draw a card if a creature died this turn", "At the beginning of your end step, draw a card if a creature died this turn."},
		{"A negative check — gain 2 life", "At the beginning of your end step, if no creatures died this turn, you gain 2 life."},
	} {
		if !traitsOf(tc).CountsDeaths {
			t.Errorf("%s: not read as a count of deaths", tc[0])
		}
	}
}
