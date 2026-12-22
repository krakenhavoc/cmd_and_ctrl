package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// #7307: "put +1/+1 counters on each other creature you control equal
// to that creature's toughness" (Canopy Gargantuan, at the beginning of
// your upkeep) puts counters on every creature its controller has as it
// resolves, as Sally Pride's "+1/+1 counter on each creature you control"
// does, so a token made by another upkeep trigger of the same batch
// should come first. The plural "counters on each" was not read as a
// count of the board, and the trigaudit9 audit left Wolfcaller's Howl's
// Wolves after the counters (seed 430908, turns 8 and 9).
func TestSuggestTriggerOrderTokensBeforePluralCountersOnEachCreature(t *testing.T) {
	gargantuan := [2]string{"Canopy Gargantuan — put +1/+1 counters on each other creature you control equal to its toughness",
		"At the beginning of your upkeep, put a number of +1/+1 counters on each other creature you control equal to that creature's toughness."}
	howl := [2]string{"Wolfcaller's Howl — create a 2/2 green Wolf for each opponent with four or more cards in hand",
		"At the beginning of your upkeep, create X 2/2 green Wolf creature tokens, where X is the number of your opponents with four or more cards in hand."}
	for _, labelOnly := range []bool{false, true} {
		g, h := gargantuan, howl
		if labelOnly {
			g[1], h[1] = "", ""
		}
		got, sorted := suggestFor(16, g, h)
		if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("label only %v: order %v (sorted %v), want Wolfcaller's Howl's Wolves before Canopy Gargantuan's counters",
				labelOnly, got, sorted)
		}
		ordered := []TriggerTraits{traitsOf(h), traitsOf(g)}
		if why := TriggerOrderSuggestedWhy(ordered, 16); !strings.Contains(why, "tokens before what counts them") {
			t.Errorf("label only %v: why %q", labelOnly, why)
		}
	}
	// Arriving the right way round, the batch keeps its order.
	if got, sorted := suggestFor(16, howl, gargantuan); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v), want the batch kept", got, sorted)
	}

	// "Two +1/+1 counters on each creature you control" counts the board
	// too, by creature type when it names one; "on each of up to two
	// target creatures" picks its creatures as it goes on the stack (CR
	// 603.3d), so a token made first is not among them.
	team := traitsOf([2]string{"Ainok Survivalist — put two +1/+1 counters on each creature you control", ""})
	if !team.CountsBoard || !team.CountsCreatures || team.CountsSubtype != "" {
		t.Errorf("team counters read as %+v", team)
	}
	elves := traitsOf([2]string{"Elvish Captain — put two +1/+1 counters on each Elf you control", ""})
	if !elves.CountsCreatures || elves.CountsSubtype != "elf" {
		t.Errorf("typed counters read as %+v", elves)
	}
	targets := traitsOf([2]string{"Trainer — put two +1/+1 counters on each of up to two target creatures", ""})
	if targets.CountsBoard {
		t.Errorf("targeted counters read as a count of the board: %+v", targets)
	}
}
