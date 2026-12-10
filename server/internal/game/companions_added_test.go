package game

import (
	"testing"

	"github.com/google/uuid"
)

// companions_added_test.go — S82 GAP9 seam S9-05 (#6479): companions added
// mid-game (The Keeper of Kaldra), each taken once on its own, and the
// "first time this ability has resolved this game" memory.

func kaldraCollection(t *testing.T) {
	withCollection(t,
		collectionCard("Helm of Kaldra", "Legendary Artifact — Equipment"),
		collectionCard("Shield of Kaldra", "Legendary Artifact — Equipment"),
		collectionCard("Sword of Kaldra", "Legendary Artifact — Equipment"))
}

func TestCompanionsAddedMidGameAreEachTakenOnce(t *testing.T) {
	kaldraCollection(t)
	g := newCompanionGame(t, 2)
	me, opp := g.Seats[0], g.Seats[1]
	toMainPhase(t, g)
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		ids = g.AddCompanionsFromOutsideForEffect(me.ID, []string{"Helm of Kaldra", "Shield of Kaldra", "Sword of Kaldra", "Not A Card"})
	})
	if len(ids) != 3 || len(me.CompanionCards()) != 3 {
		t.Fatalf("added %d (%d waiting), want the three named cards", len(ids), len(me.CompanionCards()))
	}
	for _, c := range me.CompanionCards() {
		if !c.IsCompanion || c.Owner != me.ID || !c.IsKnownTo(opp.ID) {
			t.Errorf("%s: companion %v, owner %v, known to the opponent %v", c.Name, c.IsCompanion, c.Owner, c.IsKnownTo(opp.ID))
		}
	}
	addGeneric(g, me, 6)
	if err := takeCompanion(g, me, ids[1]); err != nil {
		t.Fatalf("take the Shield: %v", err)
	}
	if err := takeCompanion(g, me, ids[1]); err == nil {
		t.Error("took the Shield twice")
	}
	if err := takeCompanion(g, me, ids[2]); err != nil {
		t.Fatalf("take the Sword: %v", err)
	}
	if !me.Hand.Contains(ids[1]) || !me.Hand.Contains(ids[2]) {
		t.Error("the taken companions are not in the hand")
	}
	if left := me.CompanionCards(); len(left) != 1 || left[0].InstanceID != ids[0] {
		t.Errorf("waiting %v, want only the Helm", left)
	}
	if err := takeCompanion(g, opp, ids[0]); err == nil {
		t.Error("an opponent took my companion")
	}
}

func TestCompanionsAddedSurviveTheSnapshot(t *testing.T) {
	kaldraCollection(t)
	g := newCompanionGame(t, 2)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		g.AddCompanionsFromOutsideForEffect(me.ID, []string{"Helm of Kaldra", "Shield of Kaldra"})
		g.NoteResolvedThisGameForEffect(me.ID, "an ability")
	})
	_, r := roundTrip(t, g)
	if n := len(r.Seats[0].CompanionCards()); n != 2 {
		t.Errorf("restored %d companions, want 2", n)
	}
	r.WithWriteLock(func() {
		if !r.ResolvedThisGameForEffect(me.ID, "an ability") || r.ResolvedThisGameForEffect(me.ID, "another ability") {
			t.Error("the resolution memory did not survive the snapshot, or leaked to another key")
		}
	})
}
