package protocol

import (
	"strings"
	"testing"
)

// #7094: a batch larger than maxExhaustiveTriggerOrder is not priced in
// every order. Swapping only neighbours stalled behind a trigger no rule
// orders against the mover; moving one trigger at a time does not.
// The player puts the batch on the stack in any order (CR 603.3b), and
// the order shown is the order the triggers resolve in.
func TestSuggestTriggerOrderMovesPastATriggerNoRuleOrders(t *testing.T) {
	cordial := [2]string{"Cordial Vampire — a +1/+1 counter on each Vampire you control",
		"Whenever this creature or another creature dies, put a +1/+1 counter on each Vampire you control."}
	crook := [2]string{"Common Crook — create a Treasure token",
		"When this creature dies, create a Treasure token. (It's an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")"}
	rider := [2]string{"Murderous Rider — put it on the bottom of its owner's library",
		"When this creature dies, put it on the bottom of its owner's library."}
	clavileno := [2]string{"Clavileño — draw a card and create a tapped 4/3 white and black Vampire Demon creature token with flying", ""}

	t.Run("seed 94103 turn 8: Clavileño's Vampire Demons before every Cordial Vampire counter", func(t *testing.T) {
		// The 18-trigger batch as it would resolve unasked. The
		// adjacent swaps moved each Clavileño past the Cordial
		// triggers after Murderous Rider's and stopped there, so ten
		// Cordial counters went on before either Vampire Demon
		// existed: "each Vampire you control" means the Vampires
		// there as the trigger resolves.
		var batch [][2]string
		for _, c := range "CCCCkCCCCCCrCCLCLC" {
			switch c {
			case 'C':
				batch = append(batch, cordial)
			case 'k':
				batch = append(batch, crook)
			case 'r':
				batch = append(batch, rider)
			case 'L':
				batch = append(batch, clavileno)
			}
		}
		got, sorted := suggestFor(30, batch...)
		if !sorted {
			t.Fatal("left as given")
		}
		firstCordial, lastClavileno := len(got), -1
		for i, x := range got {
			switch batch[x][0] {
			case cordial[0]:
				firstCordial = min(firstCordial, i)
			case clavileno[0]:
				lastClavileno = i
			}
		}
		if lastClavileno > firstCordial {
			t.Errorf("order %v: a Cordial Vampire counter resolves at %d, before the Vampire Demon at %d", got, firstCordial, lastClavileno)
		}
		// Murderous Rider and Common Crook keep their relative place.
		at := map[string]int{}
		for i, x := range got {
			at[batch[x][0]] = i
		}
		if at[crook[0]] > at[rider[0]] {
			t.Errorf("order %v: the Crook and the Rider, which no rule orders, swapped", got)
		}
	})

	t.Run("a batch no rule reads keeps its order", func(t *testing.T) {
		var batch [][2]string
		for i := 0; i < 9; i++ {
			batch = append(batch, [2]string{"Blood Artist — drain 1",
				"Whenever this creature or another creature dies, target player loses 1 life and you gain 1 life."}, rider)
		}
		got, sorted := suggestFor(30, batch...)
		if sorted {
			t.Errorf("order %v: re-sorted a batch no rule orders", got)
		}
	})

	t.Run("a draw moves before a discard past neutral triggers", func(t *testing.T) {
		// Seed 94407 turn 7: Moon-Circuit Hacker's "discard a card"
		// went before Ninja of the Deep Hours' draw, with Yuriko's
		// and Mist-Syndicate Naga's triggers between them.
		hacker := [2]string{"Moon-Circuit Hacker — you may draw a card; if you do, discard a card unless this creature entered this turn",
			"Whenever this creature deals combat damage to a player, you may draw a card. If you do, discard a card unless this creature entered this turn."}
		naga := [2]string{"Mist-Syndicate Naga — create a token copy",
			"Whenever this creature deals combat damage to a player, create a token that's a copy of this creature."}
		deep := [2]string{"Ninja of the Deep Hours — draw a card",
			"Whenever this creature deals combat damage to a player, you may draw a card."}
		goblin := [2]string{"Raging Goblin — haste", "Haste"}
		batch := [][2]string{hacker, goblin, goblin, goblin, naga, goblin, goblin, deep}
		got, _ := suggestFor(30, batch...)
		at := map[string]int{}
		for i, x := range got {
			at[batch[x][0]] = i
		}
		if at[deep[0]] > at[hacker[0]] {
			t.Errorf("order %v: the draw resolves after the discard", got)
		}
		if !strings.HasPrefix(batch[got[1]][0], "Raging Goblin") {
			t.Errorf("order %v: a trigger no rule orders moved", got)
		}
	})
}

// #7095, seed 94301 turn 8: Evolution Sage's proliferate resolved after Mossborn
// Hydra's doubling, so the Hydra's n counters became 2n+1 rather than
// 2n+2. Ob Nixilis's three counters still go first ("counters before
// what reads them").
func TestSuggestTriggerOrderProliferatesBeforeADoubling(t *testing.T) {
	obNix := [2]string{"Ob Nixilis, the Fallen — target player loses 3 life, three +1/+1 counters",
		"Landfall — Whenever a land you control enters, you may have target player lose 3 life. If you do, put three +1/+1 counters on Ob Nixilis."}
	mossborn := [2]string{"Mossborn Hydra — double its +1/+1 counters (landfall)",
		"Landfall — Whenever a land you control enters, double the number of +1/+1 counters on this creature."}
	kalonian := [2]string{"Kalonian Hydra — double the +1/+1 counters on each creature you control",
		"Whenever this creature attacks, double the number of +1/+1 counters on each creature you control."}
	sage := [2]string{"Evolution Sage — proliferate (landfall)",
		"Landfall — Whenever a land you control enters, proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)"}
	for _, tc := range []struct {
		name    string
		doubler [2]string
		batch   [][2]string
	}{
		{"as seed 94301 turn 8", mossborn, [][2]string{obNix, mossborn, sage}},
		{"already in order", mossborn, [][2]string{sage, mossborn}},
		{"Kalonian Hydra", kalonian, [][2]string{kalonian, sage}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := suggestFor(30, tc.batch...)
			at := map[string]int{}
			for i, x := range got {
				at[tc.batch[x][0]] = i
			}
			if at[sage[0]] > at[tc.doubler[0]] {
				t.Errorf("order %v: the proliferate must resolve before the doubling", got)
			}
			if _, ok := at[obNix[0]]; ok && at[obNix[0]] > at[tc.doubler[0]] {
				t.Errorf("order %v: Ob Nixilis's counters must resolve before the doubling", got)
			}
		})
	}
	if tr := TriggerTraitsOf(&StackItemView{Label: sage[0], AbilityText: sage[1]}, nil); !tr.Proliferates || tr.DoublesCounters {
		t.Errorf("Evolution Sage: %+v", tr)
	}
	if tr := TriggerTraitsOf(&StackItemView{Label: mossborn[0], AbilityText: mossborn[1]}, nil); tr.Proliferates || !tr.DoublesCounters {
		t.Errorf("Mossborn Hydra: %+v", tr)
	}
}

// #7094, seed 94110 turn 9: the move search keeps triggers no rule
// orders in the order they came in. Every Bastion of Remembrance gain
// goes before every Midnight Reaper ping, and the Reapers and Reveillarks
// keep their arrival order among themselves.
func TestSuggestTriggerOrderKeepsTiesInArrivalOrder(t *testing.T) {
	lark := [2]string{"Reveillark — return up to two small creature cards to the battlefield",
		"When this creature leaves the battlefield, return up to two target creature cards with power 2 or less from your graveyard to the battlefield."}
	reaper := [2]string{"Midnight Reaper — 1 damage to you, draw a card",
		"Whenever a nontoken creature you control dies, this creature deals 1 damage to you and you draw a card."}
	bastion := [2]string{"Bastion of Remembrance — each opponent loses 1",
		"Whenever a creature you control dies, each opponent loses 1 life and you gain 1 life."}
	batch := [][2]string{lark, lark, reaper, reaper, bastion, bastion, reaper, reaper, bastion, bastion}
	got, _ := suggestFor(8, batch...)
	want := []int{0, 1, 4, 5, 8, 9, 2, 3, 6, 7}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order %v, want %v", got, want)
		}
	}
}
