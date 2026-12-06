package game

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

// archenemy_cross_mode_test.go — GAP7 seam S7-23 (#6479): "the next time
// you would set a scheme in motion, set N schemes in motion instead" and
// "set that scheme in motion again" (CR 701.32b, 701.32c, 614.5).

func setInMotionEventCount(g *Game, actor uuid.UUID) int {
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == EventSetInMotion && ev.Actor == actor {
			n++
		}
	}
	return n
}

// The pending replacement turns the next set in motion into three, one at
// a time, and is used up by it: the set after is one scheme again.
func TestSetThreeSchemesInMotionInsteadIsUsedOnce(t *testing.T) {
	resolved := 0
	g, arch := archenemyGame(t, testSchemes(12), &resolved)
	other := g.Seats[1-arch.Seat]
	g.WithWriteLock(func() {
		if g.SetSchemesInMotionInsteadNextForEffect(other.ID, 3) {
			t.Error("a player who is not the archenemy recorded a set-in-motion replacement")
		}
		if !g.SetSchemesInMotionInsteadNextForEffect(arch.ID, 3) {
			t.Fatal("the archenemy's replacement was not recorded")
		}
	})
	before := setInMotionEventCount(g, arch.ID)
	deck := len(arch.SchemeDeckCards())
	g.WithWriteLock(func() {
		if !g.SetSchemeInMotionForEffect(arch.ID) {
			t.Fatal("nothing was set in motion")
		}
	})
	if got := setInMotionEventCount(g, arch.ID) - before; got != 3 {
		t.Fatalf("%d schemes set in motion, want 3", got)
	}
	if len(g.SchemesOf(arch.ID)) != 3 || len(arch.SchemeDeckCards()) != deck-3 {
		t.Fatalf("face up %d, deck %d (was %d)", len(g.SchemesOf(arch.ID)), len(arch.SchemeDeckCards()), deck)
	}
	if p := g.SchemesInMotionInsteadPending(arch.ID); len(p) != 0 {
		t.Fatalf("the replacement was not used up: %v", p)
	}
	before = setInMotionEventCount(g, arch.ID)
	g.WithWriteLock(func() { g.SetSchemeInMotionForEffect(arch.ID) })
	if got := setInMotionEventCount(g, arch.ID) - before; got != 1 {
		t.Fatalf("the set after the replacement set %d schemes in motion, want 1", got)
	}
}

// Two pending replacements: the first replaces the set in motion, and the
// second (614.5: not the first again) replaces the first of its three.
func TestTwoPendingSetInMotionReplacementsStack(t *testing.T) {
	resolved := 0
	g, arch := archenemyGame(t, testSchemes(12), &resolved)
	g.WithWriteLock(func() {
		g.SetSchemesInMotionInsteadNextForEffect(arch.ID, 3)
		g.SetSchemesInMotionInsteadNextForEffect(arch.ID, 3)
		g.SetSchemeInMotionForEffect(arch.ID)
	})
	if n := len(g.SchemesOf(arch.ID)); n != 5 {
		t.Fatalf("%d schemes face up, want 5", n)
	}
}

// An empty scheme deck sets nothing in motion and leaves the replacement
// waiting for a set in motion that can happen.
func TestSetInMotionReplacementWaitsForAScheme(t *testing.T) {
	resolved := 0
	g, arch := archenemyGame(t, testSchemes(12), &resolved)
	g.WithWriteLock(func() {
		saved := arch.SchemeDeck
		arch.SchemeDeck = newZone(ZoneCommand, arch.ID)
		g.SetSchemesInMotionInsteadNextForEffect(arch.ID, 3)
		if g.SetSchemeInMotionForEffect(arch.ID) {
			t.Error("an empty scheme deck set a scheme in motion")
		}
		arch.SchemeDeck = saved
	})
	if p := g.SchemesInMotionInsteadPending(arch.ID); len(p) != 1 || p[0] != 3 {
		t.Fatalf("pending %v, want [3]", p)
	}
}

// CR 701.32b: a face-up scheme set in motion again stays where it is and
// is announced again; a pending replacement sets three from the top
// instead.
func TestSetThatSchemeInMotionAgain(t *testing.T) {
	resolved := 0
	g, arch := archenemyGame(t, testSchemes(12), &resolved)
	var id uuid.UUID
	g.WithWriteLock(func() {
		g.SetSchemeInMotionForEffect(arch.ID)
		id = g.SchemesOf(arch.ID)[0].InstanceID
	})
	deck := len(arch.SchemeDeckCards())
	g.WithWriteLock(func() {
		if !g.SetThatSchemeInMotionAgainForEffect(arch.ID, id) {
			t.Fatal("the face-up scheme was not set in motion again")
		}
	})
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == EventSetInMotion && ev.CardID == id {
			n++
		}
	}
	if n != 2 || len(arch.SchemeDeckCards()) != deck || len(g.SchemesOf(arch.ID)) != 1 {
		t.Fatalf("set in motion %d times (want 2), deck %d (want %d), face up %d (want 1)",
			n, len(arch.SchemeDeckCards()), deck, len(g.SchemesOf(arch.ID)))
	}
	other := g.Seats[1-arch.Seat]
	g.WithWriteLock(func() {
		if g.SetThatSchemeInMotionAgainForEffect(other.ID, id) {
			t.Error("another player set the archenemy's scheme in motion")
		}
		if g.SetThatSchemeInMotionAgainForEffect(arch.ID, uuid.New()) {
			t.Error("an unknown scheme was set in motion")
		}
	})
	// Face down in the deck (not on top): taken out and turned face up.
	bottom := arch.SchemeDeckCards()[0].InstanceID
	g.WithWriteLock(func() {
		if !g.SetThatSchemeInMotionAgainForEffect(arch.ID, bottom) {
			t.Fatal("a scheme in the deck was not set in motion")
		}
	})
	if _, ok := g.FaceUpSchemeForEffect(bottom); !ok || len(arch.SchemeDeckCards()) != deck-1 {
		t.Fatal("the scheme from the deck is not face up")
	}
	// With a replacement pending, three from the top instead.
	before := setInMotionEventCount(g, arch.ID)
	g.WithWriteLock(func() {
		g.SetSchemesInMotionInsteadNextForEffect(arch.ID, 3)
		g.SetThatSchemeInMotionAgainForEffect(arch.ID, id)
	})
	if got := setInMotionEventCount(g, arch.ID) - before; got != 3 || len(g.SchemesOf(arch.ID)) != 5 {
		t.Fatalf("replaced: %d set in motion (want 3), face up %d (want 5)", got, len(g.SchemesOf(arch.ID)))
	}
}

func TestSchemeIsOngoingForEffect(t *testing.T) {
	resolved := 0
	cards := append(testSchemes(11), testScheme("Lasting Plot", true))
	g, arch := archenemyGame(t, cards, &resolved)
	for _, c := range arch.SchemeDeckCards() {
		if got := g.SchemeIsOngoingForEffect(c.InstanceID); got != IsOngoingScheme(c) {
			t.Errorf("%s: ongoing %v", c.Name, got)
		}
	}
	if g.SchemeIsOngoingForEffect(uuid.New()) {
		t.Error("an unknown card read as an ongoing scheme")
	}
}

// The pending replacement rides the snapshot and a clone.
func TestSchemesInMotionInsteadSurvivesSnapshotAndClone(t *testing.T) {
	resolved := 0
	g, arch := archenemyGame(t, testSchemes(12), &resolved)
	g.WithWriteLock(func() { g.SetSchemesInMotionInsteadNextForEffect(arch.ID, 3) })
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.Restore()
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if p := r.SchemesInMotionInsteadPending(arch.ID); len(p) != 1 || p[0] != 3 {
		t.Errorf("restored pending %v, want [3]", p)
	}
	c := g.Clone()
	if p := c.SchemesInMotionInsteadPending(arch.ID); len(p) != 1 || p[0] != 3 {
		t.Errorf("cloned pending %v, want [3]", p)
	}
	g.WithWriteLock(func() { g.SetSchemeInMotionForEffect(arch.ID) })
	if p := c.SchemesInMotionInsteadPending(arch.ID); len(p) != 1 {
		t.Error("the clone shares the original's pending list")
	}
}
