package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// The trigaudit14 audit's #7404 batches (lockstep heuristic games on
// feat/trigaudit13-2, seeds 770000 + 100 × table + game), fixed by the
// trig20 lane and carried here by trig21. Labels are the engine's,
// ability texts the printed lines the view carries (none for a delayed
// trigger).

var (
	trig21Mobilize   = [2]string{"Mobilize — sacrifice the Warriors", ""}
	trig21Stench     = [2]string{"Stenchskipper — if you control no Goblins, sacrifice it", "At the beginning of the end step, if you control no Goblins, sacrifice this creature."}
	trig21Throne     = [2]string{"Throne of the God-Pharaoh — each opponent loses life equal to your tapped creatures", "At the beginning of your end step, each opponent loses life equal to the number of tapped creatures you control."}
	trig21VileRedeem = [2]string{"Vile Redeemer — create a 1/1 Eldrazi Scion for each nontoken creature that died this turn", "When this creature enters, create a 1/1 colorless Eldrazi Scion creature token for each nontoken creature that died under your control this turn. They have \"Sacrifice this token: Add {C}.\""}
)

// #7404: Throne of the God-Pharaoh counts the tapped creatures its
// controller controls as it resolves. Stenchskipper's forced sacrifice
// of itself (a tapped attacker) resolved first and took a point off
// every opponent's loss (cube table C2, seed 770207, turn 6); the
// Throne first is never worse. Mobilize's Warriors the same (seed
// 770202, turn 5).
func TestSuggestTriggerOrderCountOfYourCreaturesBeforeYourOwnSacrifice(t *testing.T) {
	if tr := traitsOf(trig21Throne); !tr.CountsBoard || !tr.CountsCreatures || !tr.CountsTapped {
		t.Errorf("Throne: CountsBoard %v CountsCreatures %v CountsTapped %v, want all true", tr.CountsBoard, tr.CountsCreatures, tr.CountsTapped)
	}
	for _, tc := range []struct {
		name string
		sac  [2]string
	}{
		{"Stenchskipper", trig21Stench},
		{"Mobilize", trig21Mobilize},
	} {
		got, sorted := suggestFor(30, tc.sac, trig21Throne)
		if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the Throne (1) first; traits %+v / %+v",
				tc.name, got, sorted, traitsOf(tc.sac), traitsOf(trig21Throne))
			continue
		}
		if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(trig21Throne), traitsOf(tc.sac)}, 30); !strings.Contains(why, "a count of your creatures before your own sacrifice") {
			t.Errorf("%s: why %q", tc.name, why)
		}
	}
	// An untapped token maker does not raise a count of tapped
	// creatures: no reorder.
	spirit := [2]string{"Muster the Departed — create a 1/1 white Spirit with flying",
		"When this enchantment enters, create a 1/1 white Spirit creature token with flying."}
	if got, sorted := suggestFor(30, trig21Throne, spirit); sorted {
		t.Errorf("Throne and an untapped Spirit maker: reordered to %v", got)
	}
	// A count that reads deaths keeps its place (the sacrifice feeds it).
	if got, sorted := suggestFor(30, trig21VileRedeem, trig21Stench); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("Vile Redeemer and Stenchskipper: order %v (sorted %v), want the sacrifice first", got, sorted)
	}
}
