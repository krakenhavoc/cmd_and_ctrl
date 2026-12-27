package schedule

// Tests for a plan's last move (ADR 0215's amendment of 2026-12-27,
// #8877): what is stored, what does not count as a move, and who it is
// news to.

import (
	"testing"
	"time"
)

// move is the host changing p's start, a minute after the last thing
// that happened.
func (f *fixture) move(t *testing.T, p Plan, start time.Time) Plan {
	t.Helper()
	f.now = f.now.Add(time.Minute)
	if _, _, moved, err := f.s.Update(ctx, f.now, p.ID, p.HostUserID, Patch{StartsAt: &start}, nil); err != nil || !moved {
		t.Fatalf("move to %s: moved %v, %v", start, moved, err)
	}
	return f.get(t, p.ID)
}

func (f *fixture) get(t *testing.T, id string) Plan {
	t.Helper()
	p, _, err := f.s.Get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAMoveKeepsWhenAndTheStartBefore(t *testing.T) {
	f := newFixture(t, "ann")
	p := f.plan(t, "ann", 4)
	first := p.StartsAt
	if !p.MovedAt.IsZero() || !p.MovedFrom.IsZero() {
		t.Fatalf("a new plan has moved: %s from %s", p.MovedAt, p.MovedFrom)
	}

	// Nothing but the start is a move, the same start sent again included.
	name, players, length, zone := "Renamed", 3, 120, "UTC"
	if _, _, _, err := f.s.Update(ctx, f.now, p.ID, "ann", Patch{Name: &name, Players: &players, LengthMinutes: &length,
		Zone: &zone, Options: &Options{LFG: true}, StartsAt: &first}, nil); err != nil {
		t.Fatal(err)
	}
	if p = f.get(t, p.ID); !p.MovedAt.IsZero() || !p.MovedFrom.IsZero() {
		t.Errorf("a change that kept the start: moved %s from %s", p.MovedAt, p.MovedFrom)
	}

	second, third := first.Add(24*time.Hour), first.Add(48*time.Hour)
	p = f.move(t, p, second)
	if !p.StartsAt.Equal(second) || !p.MovedAt.Equal(f.now) || !p.MovedFrom.Equal(first) {
		t.Errorf("after a move: start %s, moved %s from %s", p.StartsAt, p.MovedAt, p.MovedFrom)
	}
	p = f.move(t, p, third)
	movedAt := f.now
	if !p.MovedAt.Equal(movedAt) || !p.MovedFrom.Equal(second) {
		t.Errorf("after a second move: moved %s from %s, want the start just before it", p.MovedAt, p.MovedFrom)
	}

	// A later change that keeps the start keeps the move.
	f.now = f.now.Add(time.Minute)
	name = "Again"
	if _, _, _, err := f.s.Update(ctx, f.now, p.ID, "ann", Patch{Name: &name}, nil); err != nil {
		t.Fatal(err)
	}
	if p = f.get(t, p.ID); !p.MovedAt.Equal(movedAt) || !p.MovedFrom.Equal(second) {
		t.Errorf("a rename changed the move: %s from %s", p.MovedAt, p.MovedFrom)
	}
}

func TestMovingStraightBackForgetsTheMove(t *testing.T) {
	f := newFixture(t, "ann")
	p := f.plan(t, "ann", 4)
	first := p.StartsAt
	f.move(t, p, first.Add(24*time.Hour))
	p = f.move(t, p, first)
	if !p.MovedAt.IsZero() || !p.MovedFrom.IsZero() {
		t.Errorf("back at the first start: moved %s from %s", p.MovedAt, p.MovedFrom)
	}
	if p.Moves != 2 {
		t.Errorf("moves = %d, want both counted", p.Moves)
	}
}

func TestMovedSinceIsForThoseWhoSaidYesBefore(t *testing.T) {
	f := newFixture(t, "ann")
	p := f.plan(t, "ann", 4)
	first := p.StartsAt
	if _, ok := p.MovedSince(t0.Add(-time.Hour)); ok {
		t.Error("a plan that never moved")
	}
	p = f.move(t, p, first.Add(24*time.Hour))
	if from, ok := p.MovedSince(p.MovedAt.Add(-time.Millisecond)); !ok || !from.Equal(first) {
		t.Errorf("before the move: %s %v", from, ok)
	}
	if _, ok := p.MovedSince(p.MovedAt.Add(time.Millisecond)); ok {
		t.Error("after the move")
	}
	p = f.openPlan(t, p)
	if _, ok := p.MovedSince(t0); ok {
		t.Error("once the doors opened")
	}
}

func TestSavedAtForIsWhenEachSeatWasSaved(t *testing.T) {
	f := newFixture(t, "ann", "bob")
	p := f.plan(t, "ann", 4)
	f.now = f.now.Add(time.Minute)
	at := f.now
	if _, _, err := f.s.Save(ctx, at, p.ID, "ann", "bob"); err != nil {
		t.Fatal(err)
	}
	got, err := f.s.SavedAtFor(ctx, "bob")
	if err != nil || len(got) != 1 || !got[p.ID].Equal(at) {
		t.Fatalf("SavedAtFor bob: %v %v", got, err)
	}
	if _, _, err := f.s.Cancel(ctx, f.now, p.ID, "ann", false); err != nil {
		t.Fatal(err)
	}
	if got, err = f.s.SavedAtFor(ctx, "bob"); err != nil || len(got) != 0 {
		t.Errorf("on a cancelled plan: %v %v", got, err)
	}
}
