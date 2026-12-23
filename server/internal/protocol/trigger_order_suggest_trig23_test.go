package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// #7433, from the trig22 audit (lockstep heuristic games on
// feat/trig22-3, threshold cube table 0, seed 850001, turn 4). Labels
// are the engine's, ability texts the printed lines.

var (
	trig23Gut = [2]string{"Gut, True-Soul Zealot — you may sacrifice another creature or an artifact; if you do, create a 4/1 black Skeleton token with menace tapped and attacking",
		"Whenever you attack, you may sacrifice another creature or an artifact. If you do, create a 4/1 black Skeleton creature token with menace that's tapped and attacking."}
	trig23Summoner = [2]string{"Scalestorm Summoner — create a 3/1 red Dinosaur if you control a creature with power 4 or greater",
		"Whenever this creature attacks, create a 3/1 red Dinosaur creature token if you control a creature with power 4 or greater."}
	trig23Finneas = [2]string{"Finneas, Ace Archer — a +1/+1 counter on each other token or Rabbit, then draw on total power 10",
		"Whenever Finneas attacks, put a +1/+1 counter on each other creature you control that's a token or a Rabbit. Then if creatures you control have total power 10 or greater, draw a card."}
	trig23Cloud = [2]string{"Cloud, Ex-SOLDIER — draw for each equipped attacker, then two Treasures on power 7",
		"Whenever Cloud attacks, draw a card for each equipped attacking creature you control. Then if Cloud has power 7 or greater, create two Treasure tokens."}
	trig23Spirit = [2]string{"Muster the Departed — create a 1/1 white Spirit with flying",
		"When this enchantment enters, create a 1/1 white Spirit creature token with flying."}
	trig23Beast = [2]string{"Rampaging Baloths — create a 4/4 green Beast",
		"Landfall — Whenever a land you control enters, you may create a 4/4 green Beast creature token."}
	trig23Aria = [2]string{"Mayael's Aria — counters on 5 power, life on 10, win on 20",
		"At the beginning of your upkeep, put a +1/+1 counter on each creature you control if you control a creature with power 5 or greater. Then you gain 10 life if you control a creature with power 10 or greater. Then you win the game if you control a creature with power 20 or greater."}
)

// Gut's Skeleton has power 4. With no other creature that big, the
// Summoner first makes no Dinosaur at all; Gut first makes both. That
// outweighs "tokens before a sacrifice of your choice", which only adds
// the Dinosaur to what Gut may sacrifice.
func TestSuggestTriggerOrderBigEnoughTokenBeforeAPowerFloor(t *testing.T) {
	if tr := traitsOf(trig23Summoner); !tr.ReadsPowerAtLeast || tr.PowerAtLeast != 4 || !tr.PowerFloorAny {
		t.Errorf("Summoner: ReadsPowerAtLeast %v PowerAtLeast %d PowerFloorAny %v, want true, 4, true",
			tr.ReadsPowerAtLeast, tr.PowerAtLeast, tr.PowerFloorAny)
	}
	if tr := traitsOf(trig23Finneas); tr.PowerAtLeast != 10 || !tr.PowerFloorTotal || tr.PowerFloorAny {
		t.Errorf("Finneas: PowerAtLeast %d PowerFloorTotal %v PowerFloorAny %v, want 10, true, false",
			tr.PowerAtLeast, tr.PowerFloorTotal, tr.PowerFloorAny)
	}
	if tr := traitsOf(trig23Aria); tr.PowerAtLeast != 5 || !tr.PowerFloorAny {
		t.Errorf("Mayael's Aria: PowerAtLeast %d PowerFloorAny %v, want 5, true", tr.PowerAtLeast, tr.PowerFloorAny)
	}
	if tr := traitsOf(trig23Gut); tr.TokenPower != 4 {
		t.Errorf("Gut: TokenPower %d, want 4", tr.TokenPower)
	}
	const rule = "a token big enough for a power check before it"
	for _, tc := range []struct {
		name         string
		maker, floor [2]string
	}{
		{"Gut before the Summoner", trig23Gut, trig23Summoner},
		{"a 4/4 Beast before the Summoner", trig23Beast, trig23Summoner},
		{"a 1/1 Spirit before Finneas's total", trig23Spirit, trig23Finneas},
	} {
		if got, sorted := suggestFor(30, tc.floor, tc.maker); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the maker (1) first; traits %+v / %+v",
				tc.name, got, sorted, traitsOf(tc.floor), traitsOf(tc.maker))
			continue
		}
		if got, _ := suggestFor(30, tc.maker, tc.floor); !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: already in order, but reordered to %v", tc.name, got)
		}
		if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(tc.maker), traitsOf(tc.floor)}, 30); !strings.Contains(why, rule) {
			t.Errorf("%s: why %q", tc.name, why)
		}
	}
	// A 1/1 does not reach the Summoner's power 4, and no token meets
	// Cloud's floor on Cloud: no reorder either way.
	for _, tc := range []struct {
		name string
		a, b [2]string
	}{
		{"a Spirit and the Summoner", trig23Spirit, trig23Summoner},
		{"a Beast and Cloud", trig23Beast, trig23Cloud},
	} {
		for _, pair := range [][2][2]string{{tc.a, tc.b}, {tc.b, tc.a}} {
			if got, sorted := suggestFor(30, pair[0], pair[1]); sorted {
				t.Errorf("%s: reordered to %v", tc.name, got)
			}
		}
	}
}
