package game

import (
	"testing"
)

// trigger_condition_own_resolutions_8534_test.go — #8534: a count of the
// item's own row's resolutions this turn (Tannuk, Memorial Ensign; Rose
// Room Treasurer). It reads the source and nothing of the event, so two
// items of the row stay interchangeable, and the "at most" form is read
// only while every item of the row in the batch is within its N.

func TestAnOwnResolutionsConditionReadsOnlyTheSource(t *testing.T) {
	f := newCondFixture(t)
	for _, c := range []FootprintStep{cond(FootprintCondOwnResolutions, 2), cond(FootprintCondOwnResolutionsAtMost, 2)} {
		a := f.mustAccess(t, c, drawOne)
		if a.ownReads {
			t.Errorf("%s reads its own event, so two items of the row would not be interchangeable", c.Cond)
		}
		if !a.reads[f.src] || len(a.reads) != 1 {
			t.Errorf("%s reads %v, want only the source", c.Cond, a.reads)
		}
		if r := f.conflict(a, f.mustAccess(t, gainOne)); r != "" {
			t.Errorf("%s beside a gain: %s, want none", c.Cond, r)
		}
	}
	if _, ok := f.access(t, cond(FootprintCondOwnResolutionsAtMost, 0), drawOne); ok {
		t.Error("an at-most count of 0 was read")
	}
}

// Two items of one Rose Room Treasurer row and a third item: the batch is
// read while the count so far plus the two is 2 or less, and not after.
func TestAnAtMostOwnResolutionsCountsTheRowsItemsInTheBatch(t *testing.T) {
	const label = "Own resolutions probe"
	for _, c := range []struct {
		before int
		items  int
		past   bool
	}{
		{0, 1, false},
		{0, 2, false},
		{1, 1, false},
		{1, 2, true},
		{2, 1, true},
		{0, 3, true},
	} {
		f := newCondFixture(t)
		for i := 0; i < c.before; i++ {
			f.g.NoteDoneThisTurn(f.src, label)
		}
		var items []*StackItem
		var accs []triggerAccess
		for i := 0; i < c.items; i++ {
			it := f.item()
			it.Label = label
			items = append(items, it)
			accs = append(accs, f.mustAccess(t, cond(FootprintCondOwnResolutionsAtMost, 2), drawOne))
		}
		other := f.item()
		other.Label = "another row"
		items = append(items, other)
		accs = append(accs, f.mustAccess(t, gainOne))
		if _, past := f.g.ownResolutionsPastLocked(items, accs); past != c.past {
			t.Errorf("%d resolved before, %d items of the row: past = %v, want %v", c.before, c.items, past, c.past)
		}
	}
}
