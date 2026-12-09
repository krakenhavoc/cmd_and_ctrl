package game

import (
	"testing"

	"github.com/google/uuid"
)

// manifest_exile_test.go — S11-10: a face-down pile in exile, shuffled and
// manifested one card at a time; an instant is manifested too (CR 701.40a).

func TestManifestShuffledFromExileManifestsEveryCard(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		for _, typ := range []string{"Creature — Bear", "Instant", "Artifact"} {
			id := uuid.New()
			c := Card{InstanceID: id, Name: typ, TypeLine: typ, Owner: me.ID, Controller: me.ID}
			c.SetFaceDown(FaceDownPermitted)
			g.Exile.PushTop(c)
			ids = append(ids, id)
		}
	})
	var entered []uuid.UUID
	g.WithWriteLock(func() {
		var err error
		if entered, err = g.ManifestShuffledFromExileForEffect(me.ID, ids); err != nil {
			t.Fatalf("manifest: %v", err)
		}
	})
	if len(entered) != 3 {
		t.Fatalf("%d entered, want 3", len(entered))
	}
	for _, id := range entered {
		c, ok := g.LookupCardForEffect(id)
		if !ok || !c.FaceDown || c.FaceDownKind != FaceDownManifested || c.Controller != me.ID {
			t.Errorf("entered %+v, want a manifested permanent of mine", c)
		}
	}
	if g.Exile.Size() != 0 {
		t.Errorf("%d cards left in exile", g.Exile.Size())
	}
}
