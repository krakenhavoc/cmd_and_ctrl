package protocol

import (
	"testing"

	"github.com/google/uuid"
)

// #6639: a hand card with jump-start or retrace carries the mana of its
// graveyard cast; a card with neither carries none.
func TestHandCardCarriesItsJumpStartAndRetraceCost(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	for _, tc := range []struct {
		name, typeLine, oracle, jump, retrace string
	}{
		{"Risk Factor", "Instant", "7f61a2a6-2fe2-48ec-8e2e-74d147be0a0a", "{2}{R}", ""},
		{"Monstrify", "Sorcery", "0f58f791-469a-4a22-996e-4906c0914858", "", "{3}{G}"},
		{"Strike It Rich", "Sorcery", "c34c17c7-3827-49a2-be25-67f44fdfe150", "", ""},
	} {
		c := rowsFixtureCard(tc.name, tc.typeLine, tc.oracle, me.ID)
		c.AddKnower(me.ID)
		g.WithWriteLock(func() { me.Hand.PushTop(c) })
		g.BumpLayerVersionForTest()
		v := findCardView(t, seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String()), c.InstanceID)
		if v.JumpStartCost != tc.jump || v.RetraceCost != tc.retrace {
			t.Errorf("%s in hand: jump_start_cost %q retrace_cost %q, want %q %q",
				tc.name, v.JumpStartCost, v.RetraceCost, tc.jump, tc.retrace)
		}
	}
}

// #6900: a dredge card in a graveyard says its N to every viewer; the
// same card in hand, and a graveyard card without dredge, do not.
func TestGraveyardCardCarriesItsDredge(t *testing.T) {
	g := buildActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	cloak := rowsFixtureCard("Moldervine Cloak", "Enchantment — Aura", "dd106f2d-5ede-43f0-928a-1ab392b90854", me.ID)
	plain := rowsFixtureCard("Strike It Rich", "Sorcery", "c34c17c7-3827-49a2-be25-67f44fdfe150", me.ID)
	held := rowsFixtureCard("Moldervine Cloak", "Enchantment — Aura", "dd106f2d-5ede-43f0-928a-1ab392b90854", me.ID)
	held.AddKnower(me.ID)
	for _, id := range []uuid.UUID{me.ID, them.ID} {
		// A card that reached a graveyard is known to every seat.
		cloak.AddKnower(id)
		plain.AddKnower(id)
	}
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(cloak)
		me.Graveyard.PushTop(plain)
		me.Hand.PushTop(held)
	})
	g.BumpLayerVersionForTest()
	for _, viewer := range []string{me.ID.String(), them.ID.String()} {
		gy := ViewOfGameFor(g, viewer).Seats[0].Graveyard
		if v := findCardView(t, gy, cloak.InstanceID); v.Dredge != 2 {
			t.Errorf("viewer %s: Moldervine Cloak in graveyard dredge %d, want 2", viewer, v.Dredge)
		}
		if v := findCardView(t, gy, plain.InstanceID); v.Dredge != 0 {
			t.Errorf("viewer %s: Strike It Rich in graveyard dredge %d, want 0", viewer, v.Dredge)
		}
	}
	v := findCardView(t, seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String()), held.InstanceID)
	if v.Dredge != 0 {
		t.Errorf("Moldervine Cloak in hand: dredge %d, want 0", v.Dredge)
	}
}
