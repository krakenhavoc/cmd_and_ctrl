package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8034: a castable face carries its own declared purpose on the wire.
// Earth, Heaven // Earth's aftermath half, is a sweep of the creatures
// without flying; the card's own purpose is the front face's, Heaven's,
// so a seat pricing a cast of Earth from the graveyard needs the face's.
func TestEarthsFaceCarriesItsOwnPurposeInTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	s39FlyerAndWalker(g, opp.ID)
	id := s39HeavenEarth(me, "graveyard")
	// A graveyard is public (CR 400.2): every seat knows the card.
	for i := range me.Graveyard.Cards {
		if c := &me.Graveyard.Cards[i]; c.InstanceID == id {
			c.KnownBy = map[uuid.UUID]bool{}
			for _, p := range g.Seats {
				c.KnownBy[p.ID] = true
			}
		}
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.S39Fund(g, me)

	view := protocol.ViewOfGameFor(g, me.ID.String())
	var card *protocol.CardView
	for i := range view.Seats {
		for j := range view.Seats[i].Graveyard.Cards {
			if c := &view.Seats[i].Graveyard.Cards[j]; c.InstanceID == id.String() {
				card = c
			}
		}
	}
	if card == nil || len(card.Faces) != 2 {
		t.Fatalf("the graveyard view does not carry Heaven // Earth's faces: %+v", card)
	}
	earth := card.Faces[1]
	if !earth.CastableHere {
		t.Fatalf("Earth is not castable from the graveyard on the wire: %+v", earth)
	}
	if earth.Purpose == nil || earth.Purpose.Sweep == nil {
		t.Fatalf("Earth's face carries no sweep: %+v", earth.Purpose)
	}
	if s := earth.Purpose.Sweep; s.Matches != "creatures" || s.How != "damage" || !s.AmountIsX {
		t.Errorf("Earth's sweep is %+v, want creatures, damage, X", s)
	}
	// Heaven is the face that is up: its purpose is the card's own.
	if card.Faces[0].Purpose != nil {
		t.Errorf("Heaven's face, the one that is up, carries a purpose of its own: %+v", card.Faces[0].Purpose)
	}
	if card.Purpose == nil || card.Purpose.Sweep == nil {
		t.Errorf("the card's own purpose, Heaven's, is %+v, want its sweep", card.Purpose)
	}
}
