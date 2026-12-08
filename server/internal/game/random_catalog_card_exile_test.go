package game

import (
	"testing"

	"github.com/google/uuid"
)

// S9-15 (#6479): "conjure a random Dinosaur card into exile" (Etali, Primal
// Garden) lands one matching catalog card in the shared exile zone, face up,
// conjured and owned by the player; a token card cannot be made there.
func TestConjureRandomCatalogCardIntoExile(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	withCatalogPool(t,
		poolCard("Raging Regisaur", "Creature — Dinosaur", "{2}{R}{G}"),
		poolCard("Grizzly Bears", "Creature — Bear", "{1}{G}"),
	)
	var ids []uuid.UUID
	var err error
	g.WithWriteLock(func() {
		ids, err = g.ConjureRandomCatalogCardForEffect(ConjureSpec{Player: me.ID, Zone: ZoneExile}, CatalogCardFilter{Subtype: "Dinosaur"})
	})
	if err != nil || len(ids) != 1 {
		t.Fatalf("conjure into exile: ids %v err %v", ids, err)
	}
	c := g.findCardByIDLocked(ids[0])
	if c == nil || !g.Exile.Contains(ids[0]) || c.Name != "Raging Regisaur" || !c.Conjured || c.Owner != me.ID || c.FaceDown {
		t.Fatalf("exiled card %+v, want a face-up conjured Raging Regisaur owned by me in exile", c)
	}
	g.WithWriteLock(func() {
		_, err = g.ConjureRandomCatalogCardForEffect(ConjureSpec{Player: me.ID, Zone: ZoneExile, TokenCard: true}, CatalogCardFilter{Subtype: "Dinosaur"})
	})
	if err != ErrInvalidParam {
		t.Fatalf("token card into exile: err %v, want ErrInvalidParam", err)
	}
}
