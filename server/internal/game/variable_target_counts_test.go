package game

import (
	"testing"

	"github.com/google/uuid"
)

// variable_target_counts_test.go — the S82 seam variable-target-counts
// (#5458). CR 601.2c: the number of targets is fixed before they are
// chosen; CR 601.2b moves a choice that defines a variable to the
// announcement.

func vtcRefs(slot int, n int) []TargetRef {
	out := make([]TargetRef, n)
	for i := range out {
		out[i] = TargetRef{Kind: TargetCard, ID: uuid.New(), Slot: slot}
	}
	return out
}

// "Up to twice X": X=2 is a ceiling of four (#5514).
func TestXFactorDoublesAnUpToXCount(t *testing.T) {
	steps := []AnnouncedClause{{Clause: TargetSpec{CountFromX: true, UpToX: true, XFactor: 2}}}
	idx := resolveStepCountsFromX(steps, 2)
	if len(idx) != 1 || steps[0].Clause.Min != 0 || steps[0].Clause.Max != 4 {
		t.Fatalf("bound to %d..%d (steps %v), want 0..4", steps[0].Clause.Min, steps[0].Clause.Max, idx)
	}
	if _, bad := xCountMismatch(steps[0], vtcRefs(0, 4), 2); bad {
		t.Error("four targets at X=2 refused")
	}
	if _, bad := xCountMismatch(steps[0], vtcRefs(0, 5), 2); !bad {
		t.Error("five targets at X=2 accepted")
	}
	plain := AnnouncedClause{Clause: TargetSpec{UpToX: true}}
	if _, bad := xCountMismatch(plain, vtcRefs(0, 3), 2); !bad {
		t.Error("a clause with no factor took three targets at X=2")
	}
}

// CR 602.2b: the counters a cost removes fix the count exactly (#5602).
func TestCountFromCountersRemovedBindsExactly(t *testing.T) {
	steps := []AnnouncedClause{{Clause: TargetSpec{CountFromCountersRemoved: true}}, {Slot: 1, Clause: TargetSpec{Min: 1, Max: 1}}}
	idx := resolveStepCountsFromCounters(steps, 3)
	if len(idx) != 1 || idx[0] != 0 {
		t.Fatalf("counted steps %v, want [0]", idx)
	}
	if c := steps[0].Clause; c.Min != 3 || c.Max != 3 || c.CountFromCountersRemoved {
		t.Errorf("bound to %d..%d, flag %v; want 3..3 and the flag cleared", c.Min, c.Max, c.CountFromCountersRemoved)
	}
	if c := steps[1].Clause; c.Min != 1 || c.Max != 1 {
		t.Error("a printed count was rewritten")
	}
}

var testPickCount = RegisterPickCount("test/5628-pick-count", func(_ *Game, _, picked uuid.UUID) int {
	return testPickCounts[picked]
})

var testPickCounts = map[uuid.UUID]int{}

// CR 601.2b: the anchor's pick fixes the ceiling; none picked, or a
// ceiling of 0, leaves nothing to pick (#5628).
func TestBindPickCountsReadsTheAnchorPick(t *testing.T) {
	two, none := uuid.New(), uuid.New()
	testPickCounts[two], testPickCounts[none] = 2, 0
	clause := func() []AnnouncedClause {
		return []AnnouncedClause{
			{Slot: 0, Clause: TargetSpec{Players: true, Min: 1, Max: 1}},
			{Slot: 1, Clause: TargetSpec{Zones: []ZoneKind{ZoneGraveyard}, MaxFromPick: testPickCount, MaxFromPickSlot: 0}},
		}
	}
	g := &Game{}
	steps := clause()
	g.bindPickCountsLocked(steps, uuid.New(), []TargetRef{{Kind: TargetPlayer, ID: two, Slot: 0}})
	if c := steps[1].Clause; c.Min != 0 || c.Max != 2 || len(c.Zones) != 1 || !c.MaxFromPick.IsZero() {
		t.Errorf("bound to %d..%d zones %v, want 0..2 in the graveyard", c.Min, c.Max, c.Zones)
	}
	steps = clause()
	g.bindPickCountsLocked(steps, uuid.New(), []TargetRef{{Kind: TargetPlayer, ID: none, Slot: 0}})
	if c := steps[1].Clause; c.Max != 1 || len(c.Zones) != 0 || c.Players {
		t.Errorf("a ceiling of 0 left something to pick: %d zones %v", c.Max, c.Zones)
	}
	steps = clause()
	g.bindPickCountsLocked(steps, uuid.New(), nil)
	if c := steps[1].Clause; len(c.Zones) != 0 {
		t.Error("no anchor pick left the clause open")
	}
}

func TestRegisterPickCountRefusesADuplicate(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a duplicate pick count was registered")
		}
	}()
	RegisterPickCount("test/5628-pick-count", func(*Game, uuid.UUID, uuid.UUID) int { return 0 })
}
