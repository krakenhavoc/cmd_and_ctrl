package game

import "testing"

// once_each_turn_footprint_test.go — #9977: a "Do this only once each turn"
// tally (FootprintCondOnceEachTurn, CR 603.2h). It reads nothing another
// row can change, and two items of one row of one object tie on it when
// they can do different things.

func TestAOnceEachTurnConditionReadsNothingElse(t *testing.T) {
	f := newCondFixture(t)
	a := f.mustAccess(t, cond(FootprintCondOnceEachTurn, 0), drawOne)
	if !a.onceEachTurn {
		t.Fatal("the step did not mark the item")
	}
	if a.ownReads || len(a.reads) != 0 {
		t.Errorf("the tally reads its event or an object: ownReads %v, reads %v", a.ownReads, a.reads)
	}
	if r := f.conflict(a, f.mustAccess(t, gainOne)); r != "" {
		t.Errorf("beside a gain: %s, want none", r)
	}
}

func TestOnceEachTurnItemsOfOneRowTieWhenTheyDiffer(t *testing.T) {
	const label = "Once each turn probe"
	for _, c := range []struct {
		name    string
		amounts []int
		other   string // another row's label, or "" for none
		srcTwo  bool   // the second item comes from another object
		tie     bool
	}{
		{name: "one item", amounts: []int{3}, other: "another row"},
		{name: "two of one size", amounts: []int{2, 2}},
		{name: "two sizes", amounts: []int{3, 2}, tie: true},
		{name: "two sizes beside another row", amounts: []int{3, 2}, other: "another row", tie: true},
		{name: "two sources", amounts: []int{3, 2}, srcTwo: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newCondFixture(t)
			var items []*StackItem
			var accs []triggerAccess
			for i, n := range c.amounts {
				it := f.item()
				it.Label = label
				it.Trigger = &TriggerContext{Event: Event{Kind: EventChangeLife, Amount: n}}
				if c.srcTwo && i == 1 {
					it.SourceEpoch++
				}
				items = append(items, it)
				accs = append(accs, f.mustAccess(t, cond(FootprintCondOnceEachTurn, 0), drawOne))
			}
			if c.other != "" {
				o := f.item()
				o.Label = c.other
				items = append(items, o)
				accs = append(accs, f.mustAccess(t, gainOne))
			}
			if _, tie := onceEachTurnTie(items, accs); tie != c.tie {
				t.Errorf("tie = %v, want %v", tie, c.tie)
			}
		})
	}
}
