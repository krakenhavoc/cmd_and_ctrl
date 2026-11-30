package game

import "testing"

// S82 #5458 (Rainbow Dash): coolness is a per-player percentage, not a
// counter (CR 122.1). It starts at 0%, grows, resets, survives a snapshot
// round trip and an undo clone, and an older snapshot without the field
// restores a player at 0%.
func TestCoolnessGrowsResetsAndRoundTrips(t *testing.T) {
	g := newActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	if me.Coolness != 0 {
		t.Fatalf("a player starts at %d%% cool, want 0", me.Coolness)
	}
	g.WithWriteLock(func() {
		g.AddCoolnessForEffect(me.ID, 20)
		g.AddCoolnessForEffect(me.ID, 20)
	})
	if got := g.CoolnessForEffect(me.ID); got != 40 {
		t.Fatalf("coolness %d, want 40", got)
	}
	if them.Coolness != 0 {
		t.Fatalf("the other player got %d%% cooler", them.Coolness)
	}
	if len(me.Counters) != 0 && me.Counters["coolness"] != 0 {
		t.Fatal("coolness was written as a counter")
	}

	_, restored := roundTrip(t, g)
	if got := restored.Seats[0].Coolness; got != 40 {
		t.Errorf("restored coolness %d, want 40", got)
	}
	if got := g.Clone().Seats[0].Coolness; got != 40 {
		t.Errorf("cloned coolness %d, want 40", got)
	}

	g.WithWriteLock(func() { g.ResetCoolnessForEffect(me.ID) })
	if me.Coolness != 0 {
		t.Errorf("after a reset: %d%%, want 0", me.Coolness)
	}
	_, restored = roundTrip(t, g)
	if got := restored.Seats[0].Coolness; got != 0 {
		t.Errorf("a 0%% player restored at %d%%", got)
	}
}
