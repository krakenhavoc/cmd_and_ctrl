package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// The trigaudit14 audit's batches (lockstep heuristic games on
// feat/trigaudit13-2, seeds 770000 + 100 × table + game), fixed by the
// trig20 lane. Labels are the engine's, ability texts the printed lines
// the view carries (none for a delayed trigger).

var (
	trig20Muster = [2]string{"Muster the Departed — morbid, populate",
		"Morbid — At the beginning of your end step, if a creature died this turn, populate. (Create a token that's a copy of a creature token you control.)"}
	trig20Mobilize    = [2]string{"Mobilize — sacrifice the Warriors", ""}
	trig20Stench      = [2]string{"Stenchskipper — if you control no Goblins, sacrifice it", "At the beginning of the end step, if you control no Goblins, sacrifice this creature."}
	trig20Throne      = [2]string{"Throne of the God-Pharaoh — each opponent loses life equal to your tapped creatures", "At the beginning of your end step, each opponent loses life equal to the number of tapped creatures you control."}
	trig20Ritual      = [2]string{"Birthing Ritual — look at the top seven cards of your library; you may sacrifice a creature", "At the beginning of your end step, if you control a creature, look at the top seven cards of your library. Then you may sacrifice a creature. If you do, you may put a creature card with mana value X or less from among those cards onto the battlefield, where X is 1 plus the sacrificed creature's mana value. Put the rest on the bottom of your library in a random order."}
	trig20Ghostway    = [2]string{"Ghostway — return the exiled creatures", ""}
	trig20Gisa        = [2]string{"Gisa, Glorious Resurrector — put all creature cards exiled with Gisa onto the battlefield under your control; they gain decayed", "At the beginning of your upkeep, put all creature cards exiled with Gisa onto the battlefield under your control. They gain decayed."}
	trig20Taskmaster  = [2]string{"Demonic Taskmaster — sacrifice a creature other than this creature", "At the beginning of your upkeep, sacrifice a creature other than this creature."}
	trig20VileRedeem  = [2]string{"Vile Redeemer — create a 1/1 Eldrazi Scion for each nontoken creature that died this turn", "When this creature enters, create a 1/1 colorless Eldrazi Scion creature token for each nontoken creature that died under your control this turn. They have \"Sacrifice this token: Add {C}.\""}
	trig20Bottled     = [2]string{"Bottled Cloister — return the exiled cards to their owner's hand", "At the beginning of your upkeep, return all cards exiled with this artifact to their owner's hand and you draw a card."}
	trig20Dimensional = [2]string{"Dimensional Breach — that player returns one of the exiled cards they own", "At the beginning of each player's upkeep, that player returns one of the exiled cards they own to the battlefield."}
)

// #7402: Muster the Departed's "Morbid — At the beginning of your end
// step, if a creature died this turn, populate" is an intervening "if"
// (CR 603.4): it only triggered because a creature had died, so a
// sacrifice first cannot make it true. It was read as a count of deaths,
// and Mobilize's sacrifice of the Warriors was moved before the populate
// (cube table C5, seed 770502, turn 16), leaving no Warrior to copy.
func TestSuggestTriggerOrderMorbidConditionIsNoCountOfDeaths(t *testing.T) {
	if tr := traitsOf(trig20Muster); tr.CountsDeaths {
		t.Errorf("Muster the Departed: CountsDeaths, want the morbid condition left out; traits %+v", tr)
	}
	if got, sorted := suggestFor(30, trig20Muster, trig20Mobilize); sorted {
		t.Errorf("the audit's batch: reordered to %v, want Muster's populate to keep its place before the sacrifice", got)
	}
	// What counts deaths as it resolves still does.
	if tr := traitsOf(trig20VileRedeem); !tr.CountsDeaths {
		t.Errorf("Vile Redeemer: not CountsDeaths")
	}
	effectSide := [2]string{"Tragic Arrogance — draw a card if a creature died this turn",
		"At the beginning of your end step, draw a card if a creature died this turn."}
	if tr := traitsOf(effectSide); !tr.CountsDeaths {
		t.Errorf("an effect-side \"if a creature died this turn\": not CountsDeaths")
	}
}

// #7404: Throne of the God-Pharaoh counts the tapped creatures its
// controller controls as it resolves. Stenchskipper's forced sacrifice
// of itself (a tapped attacker) resolved first and took a point off
// every opponent's loss (cube table C2, seed 770207, turn 6); the
// Throne first is never worse. Mobilize's Warriors the same (seed
// 770202, turn 5).
func TestSuggestTriggerOrderCountOfYourCreaturesBeforeYourOwnSacrifice(t *testing.T) {
	if tr := traitsOf(trig20Throne); !tr.CountsBoard || !tr.CountsCreatures || !tr.CountsTapped {
		t.Errorf("Throne: CountsBoard %v CountsCreatures %v CountsTapped %v, want all true", tr.CountsBoard, tr.CountsCreatures, tr.CountsTapped)
	}
	for _, tc := range []struct {
		name string
		sac  [2]string
	}{
		{"Stenchskipper", trig20Stench},
		{"Mobilize", trig20Mobilize},
	} {
		got, sorted := suggestFor(30, tc.sac, trig20Throne)
		if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the Throne (1) first; traits %+v / %+v",
				tc.name, got, sorted, traitsOf(tc.sac), traitsOf(trig20Throne))
			continue
		}
		if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(trig20Throne), traitsOf(tc.sac)}, 30); !strings.Contains(why, "a count of your creatures before your own sacrifice") {
			t.Errorf("%s: why %q", tc.name, why)
		}
	}
	// An untapped token maker does not raise a count of tapped
	// creatures: no reorder.
	spirit := [2]string{"Muster the Departed — create a 1/1 white Spirit with flying",
		"When this enchantment enters, create a 1/1 white Spirit creature token with flying."}
	if got, sorted := suggestFor(30, trig20Throne, spirit); sorted {
		t.Errorf("Throne and an untapped Spirit maker: reordered to %v", got)
	}
	// A count that reads deaths keeps its place (the sacrifice feeds it).
	if got, sorted := suggestFor(30, trig20VileRedeem, trig20Stench); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("Vile Redeemer and Stenchskipper: order %v (sorted %v), want the sacrifice first", got, sorted)
	}
}

// #7403: Birthing Ritual chooses its sacrifice as it resolves, so
// Ghostway's return of the creatures it exiled first only widens the
// choice (cube table C3, seed 770307, turn 11). Gisa's put of the
// creature cards exiled with her before Demonic Taskmaster's sacrifice
// the same (table C0, seed 770006, turn 11). A return to hand, and
// another player's return, keep their place.
func TestSuggestTriggerOrderReturnOfYourExiledCreaturesBeforeASacrificeOfYourChoice(t *testing.T) {
	for _, tc := range []struct {
		name     string
		ret, sac [2]string
	}{
		{"Ghostway before Birthing Ritual", trig20Ghostway, trig20Ritual},
		{"Gisa before Demonic Taskmaster", trig20Gisa, trig20Taskmaster},
	} {
		got, sorted := suggestFor(30, tc.sac, tc.ret)
		if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the return (1) first; traits %+v / %+v",
				tc.name, got, sorted, traitsOf(tc.sac), traitsOf(tc.ret))
			continue
		}
		if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(tc.ret), traitsOf(tc.sac)}, 30); !strings.Contains(why, "a return of your exiled creatures before a sacrifice of your choice") {
			t.Errorf("%s: why %q", tc.name, why)
		}
		// Already in that order: kept.
		if got, _ := suggestFor(30, tc.ret, tc.sac); !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s, return first: order %v", tc.name, got)
		}
	}
	for _, tc := range []struct {
		name string
		ret  [2]string
	}{
		{"Bottled Cloister's return to hand", trig20Bottled},
		{"Dimensional Breach's other player's return", trig20Dimensional},
	} {
		if tr := traitsOf(tc.ret); tr.ReturnsOwnExiled {
			t.Errorf("%s: ReturnsOwnExiled", tc.name)
		}
	}
}
