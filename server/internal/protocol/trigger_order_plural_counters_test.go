package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// trigger_order_plural_counters_test.go is #7307 (trigaudit9, seed 430908,
// turns 8 and 9, table E3): Canopy Gargantuan's upkeep trigger, "put a
// number of +1/+1 counters on each other creature you control equal to
// that creature's toughness", puts counters on every creature its
// controller has as it resolves (CR 603.3b lets the active player order
// the batch). The pre-sort read the singular "+1/+1 counter on each …" as
// a count of the board (#6766, #7250) but not the plural, so it kept
// Wolfcaller's Howl's Wolves after the counters, and the Wolves missed
// them. "+1/+1 counters on each of up to two target creatures" picks its
// creatures as the trigger goes on the stack (CR 603.3d), so it counts
// nothing.

var (
	canopyLabel = [2]string{"Canopy Gargantuan — put +1/+1 counters on each other creature you control equal to its toughness", ""}
	canopyText  = [2]string{canopyLabel[0],
		"At the beginning of your upkeep, put a number of +1/+1 counters on each other creature you control equal to that creature's toughness."}
	howlLabel = [2]string{"Wolfcaller's Howl — create a 2/2 green Wolf for each opponent with four or more cards in hand", ""}
	howlText  = [2]string{howlLabel[0],
		"At the beginning of your upkeep, create X 2/2 green Wolf creature tokens, where X is the number of your opponents with four or more cards in hand."}
)

func TestSuggestTriggerOrderWolvesBeforeCanopyGargantuansCounters(t *testing.T) {
	for _, tc := range []struct {
		name         string
		canopy, howl [2]string
	}{
		{"labels only", canopyLabel, howlLabel},
		{"printed text", canopyText, howlText},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The batch as it arrived at seed 430908: the counters first.
			if got, sorted := suggestFor(30, tc.canopy, tc.howl); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
				t.Errorf("order %v (sorted %v): the Wolves must resolve before the counters", got, sorted)
			}
			// The other arrival order keeps the Wolves first.
			if got, _ := suggestFor(30, tc.howl, tc.canopy); !reflect.DeepEqual(got, []int{0, 1}) {
				t.Errorf("order %v: the Wolves must resolve before the counters", got)
			}
			if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(tc.howl), traitsOf(tc.canopy)}, 30); !strings.Contains(why, "tokens before what counts them") {
				t.Errorf("why %q, want it to name \"tokens before what counts them\"", why)
			}
		})
	}
}

// The plural is read by creature type as the singular is (#6766): an Elf
// count takes an Elf token first, and a Saproling is no Elf.
func TestSuggestTriggerOrderPluralCountersByCreatureType(t *testing.T) {
	elves := [2]string{"Elvish Warmaster — put two +1/+1 counters on each Elf you control", ""}
	elf := [2]string{"Elf Maker — create a 1/1 green Elf Warrior creature token", ""}
	saproling := [2]string{"Sporemound — create a 1/1 green Saproling creature token", ""}
	if got, sorted := suggestFor(30, elves, elf); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): the Elf must resolve before the counters on each Elf", got, sorted)
	}
	if got, sorted := suggestFor(30, elves, saproling); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): a Saproling is no Elf, want the batch kept", got, sorted)
	}
}

// "On each of up to two target creatures" chooses its creatures as the
// trigger goes on the stack (CR 603.3d): a token made first is not among
// them, so the batch keeps its order.
func TestSuggestTriggerOrderPluralCountersOnTargetsCountNothing(t *testing.T) {
	targets := [2]string{"Targeted Growth — put two +1/+1 counters on each of up to two target creatures", ""}
	wolf := [2]string{"Wolf Maker — create a 2/2 green Wolf creature token", ""}
	if got, sorted := suggestFor(30, targets, wolf); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): targets are chosen as the trigger goes on the stack, want the batch kept", got, sorted)
	}
}
