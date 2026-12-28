package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// team_trigger_order_test.go: CR 805.7 at a Two-Headed Giant table (ADR
// 0248 §7), checked against the pinned CR (2026-09-25).

// queueTwoTriggersPerSeat queues two differing triggers for every seat,
// sets every seat to be asked every time, and runs the drain. It returns
// each seat's two item IDs.
func queueTwoTriggersPerSeat(t *testing.T, g *Game) [][]uuid.UUID {
	t.Helper()
	ids := make([][]uuid.UUID, len(g.Seats))
	g.WithWriteLock(func() {
		for s, p := range g.Seats {
			p.TriggerOrder = TriggerOrderAlways
			for k := range 2 {
				id := uuid.New()
				ids[s] = append(ids[s], id)
				g.PendingTriggers = append(g.PendingTriggers, &StackItem{
					ID: id, Kind: StackItemTriggered, Controller: p.ID, Owner: p.ID,
					SourceCardID: uuid.New(), Label: p.Name + " trigger " + string(rune('A'+k)),
				})
			}
		}
		if g.drainPendingTriggersAPNAPLocked() {
			t.Fatal("the drain placed the triggers without asking for an order")
		}
	})
	return ids
}

// triggerOrderPrompts are the open trigger-order prompts by chooser.
func triggerOrderPrompts(g *Game) map[uuid.UUID]*PendingChoice {
	out := make(map[uuid.UUID]*PendingChoice)
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceTriggerOrder {
			out[c.Chooser] = c
		}
	}
	return out
}

// CR 805.7: "the members of the active team put all triggered abilities
// any of them controls on the stack in any order they choose, then the
// members of each nonactive team in turn order do the same." Each team
// gets one ordering prompt for both of its players' triggers, asked of its
// primary player (CR 805.2), the active team's answer may interleave its
// two players' triggers, and the whole active team's set goes on the
// stack before the nonactive team's, so the nonactive team's resolve
// first.
func TestCR8057EachTeamOrdersAllItsPlayersTriggersTogether(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	a := g.Turn.ActiveSeat
	if a != 0 && a != 2 {
		t.Fatalf("setup: active seat %d is not a primary seat", a)
	}
	mate, other := a+1, 2-a
	ids := queueTwoTriggersPerSeat(t, g)

	prompts := triggerOrderPrompts(g)
	if len(prompts) != 2 {
		t.Fatalf("%d trigger-order prompts, want one per team", len(prompts))
	}
	for _, seat := range []int{mate, other + 1} {
		if prompts[g.Seats[seat].ID] != nil {
			t.Errorf("seat %d, not its team's primary player, was asked to order", seat)
		}
	}
	active := prompts[g.Seats[a].ID]
	nonactive := prompts[g.Seats[other].ID]
	if active == nil || nonactive == nil {
		t.Fatal("a team's primary player was not asked to order its team's triggers")
	}
	wantSet := func(c *PendingChoice, seats ...int) {
		t.Helper()
		var want []uuid.UUID
		for _, s := range seats {
			want = append(want, ids[s]...)
		}
		got := slices.Clone(c.TriggerOrderIDs)
		less := func(x, y uuid.UUID) int { return slices.Compare(x[:], y[:]) }
		slices.SortFunc(got, less)
		slices.SortFunc(want, less)
		if !slices.Equal(got, want) {
			t.Errorf("seat %d's prompt orders %d triggers, want its team's %d", seats[0], len(got), len(want))
		}
	}
	wantSet(active, a, mate)
	wantSet(nonactive, other, other+1)

	// The active team interleaves: teammate, primary, teammate, primary.
	resolution := []uuid.UUID{ids[mate][0], ids[a][0], ids[mate][1], ids[a][1]}
	if err := g.ResolveTriggerOrder(active.ID, g.Seats[a].ID, resolution); err != nil {
		t.Fatalf("the active team's order: %v", err)
	}
	if err := g.ResolveTriggerOrder(nonactive.ID, g.Seats[other].ID, slices.Clone(nonactive.TriggerOrderIDs)); err != nil {
		t.Fatalf("the nonactive team's order: %v", err)
	}
	if len(g.PendingTriggers) != 0 {
		t.Fatalf("%d triggers still waiting after both teams ordered", len(g.PendingTriggers))
	}
	seq := func(id uuid.UUID) uint64 {
		t.Helper()
		it := g.StackMeta[id]
		if it == nil {
			t.Fatalf("trigger %s is not on the stack", id)
		}
		return it.Seq
	}
	// Resolution order is the reverse of placement: a higher Seq resolves
	// first.
	for i := 1; i < len(resolution); i++ {
		if seq(resolution[i-1]) <= seq(resolution[i]) {
			t.Errorf("the active team's trigger %d of its chosen order resolves after trigger %d", i-1, i)
		}
	}
	for _, s := range []int{other, other + 1} {
		for _, id := range ids[s] {
			for _, mine := range resolution {
				if seq(id) <= seq(mine) {
					t.Errorf("seat %d's trigger went on the stack before an active-team trigger; the nonactive team's must resolve first", s)
				}
			}
		}
	}
}

// Without teams each player still orders their own triggers (CR 603.3b,
// 101.4): one prompt per seat, holding that seat's triggers only.
func TestFreeForAllEachPlayerOrdersTheirOwnTriggers(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	ids := queueTwoTriggersPerSeat(t, g)
	prompts := triggerOrderPrompts(g)
	if len(prompts) != len(g.Seats) {
		t.Fatalf("%d trigger-order prompts, want one per seat", len(prompts))
	}
	for s, p := range g.Seats {
		c := prompts[p.ID]
		if c == nil {
			t.Fatalf("seat %d was not asked", s)
		}
		for _, id := range c.TriggerOrderIDs {
			if !slices.Contains(ids[s], id) {
				t.Errorf("seat %d's prompt holds another seat's trigger", s)
			}
		}
	}
}

// #8931: a team batch whose triggers are all one player's is asked of
// that player, not the primary player, and read with their preference.
// A batch with both players' triggers still goes to the primary player.
func TestTwoHeadedGiantTeammatesOwnBatchIsAskedOfThem(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	a := g.Turn.ActiveSeat
	if a != 0 && a != 2 {
		t.Fatalf("setup: active seat %d is not a primary seat", a)
	}
	primary, mate := g.Seats[a], g.Seats[a+1]
	g.WithWriteLock(func() {
		primary.TriggerOrder = TriggerOrderNever
		mate.TriggerOrder = TriggerOrderAlways
		for k := range 2 {
			g.PendingTriggers = append(g.PendingTriggers, &StackItem{
				ID: uuid.New(), Kind: StackItemTriggered, Controller: mate.ID, Owner: mate.ID,
				SourceCardID: uuid.New(), Label: mate.Name + " trigger " + string(rune('A'+k)),
			})
		}
		if g.drainPendingTriggersAPNAPLocked() {
			t.Fatal("the drain placed the teammate's triggers without asking them, though they ask every time")
		}
	})
	prompts := triggerOrderPrompts(g)
	if len(prompts) != 1 || prompts[mate.ID] == nil {
		t.Fatalf("prompts %v, want one, asked of the teammate %s", prompts, mate.ID)
	}
}
