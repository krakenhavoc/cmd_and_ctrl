package game

import (
	"testing"

	"github.com/google/uuid"
)

// exiled_turn_face_down_test.go — S11-10: exiled cards turned face down
// afterwards, looked at by one player, turned face up again.

func TestExiledCardsTurnedFaceDownHideFromEveryone(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id := uuid.New()
	g.WithWriteLock(func() {
		g.Exile.PushTop(Card{InstanceID: id, Name: "Exiled Card", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID,
			KnownBy: map[uuid.UUID]bool{me.ID: true, opp.ID: true}})
	})
	var turned []uuid.UUID
	g.WithWriteLock(func() { turned = g.TurnExiledFaceDownForEffect([]uuid.UUID{id, uuid.New()}) })
	if len(turned) != 1 || turned[0] != id {
		t.Fatalf("turned %v", turned)
	}
	c, _ := g.LookupCardForEffect(id)
	if !c.FaceDown || c.FaceDownKind != FaceDownPermitted || len(c.KnownBy) != 0 {
		t.Fatalf("face down %v kind %q knowers %v", c.FaceDown, c.FaceDownKind, c.KnownBy)
	}
	g.WithWriteLock(func() {
		if again := g.TurnExiledFaceDownForEffect([]uuid.UUID{id}); len(again) != 0 {
			t.Error("a face-down card was turned again")
		}
		g.LookAtFaceDownExileForEffect(me.ID, []uuid.UUID{id})
	})
	c, _ = g.LookupCardForEffect(id)
	if !c.KnownBy[me.ID] || c.KnownBy[opp.ID] {
		t.Errorf("knowers %v, want only the looker", c.KnownBy)
	}
	g.WithWriteLock(func() { g.TurnExiledFaceUpForEffect(uuid.Nil, id, "test") })
	c, _ = g.LookupCardForEffect(id)
	if c.FaceDown || !c.KnownBy[opp.ID] {
		t.Errorf("turned face up: face down %v, knowers %v", c.FaceDown, c.KnownBy)
	}
}
