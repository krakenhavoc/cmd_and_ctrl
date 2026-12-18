package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// exile_purpose_view_test.go — #6712. A face-up card in exile carries its
// declared purpose, as a hand card does, because a seat casts from there:
// Arcane Bombardment's free copy of Blasphemous Act read as an undeclared
// spell and the bot cast it into Kokusho at 1 life. A face-down exile
// still loses it to the redaction.
func TestExileCardCarriesItsPurpose(t *testing.T) {
	g := buildActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	const blasphemousAct = "7a2484a9-04fd-41a0-8224-610c1c07ed10"

	up := game.NewCard("Blasphemous Act", me.ID)
	up.TypeLine = "Sorcery"
	up.OracleID = blasphemousAct
	up.KnownBy = map[uuid.UUID]bool{me.ID: true, them.ID: true}
	down := game.NewCard("Blasphemous Act", me.ID)
	down.TypeLine = "Sorcery"
	down.OracleID = blasphemousAct
	down.FaceDown = true
	down.KnownBy = map[uuid.UUID]bool{me.ID: true}
	g.WithWriteLock(func() {
		g.Exile.PushTop(up)
		g.Exile.PushTop(down)
	})

	find := func(v GameView, id uuid.UUID) CardView {
		t.Helper()
		for _, c := range v.Exile.Cards {
			if c.InstanceID == id.String() {
				return c
			}
		}
		t.Fatalf("card %s missing from the exile view", id)
		return CardView{}
	}
	for _, seat := range []uuid.UUID{me.ID, them.ID} {
		c := find(ViewOfGameFor(g, seat.String()), up.InstanceID)
		if c.Purpose == nil || c.Purpose.Sweep == nil || c.Purpose.Sweep.Matches != "creatures" {
			t.Errorf("seat %s: face-up exiled Blasphemous Act purpose = %+v, want its creature sweep", seat, c.Purpose)
		}
	}
	if c := find(ViewOfGameFor(g, them.ID.String()), down.InstanceID); c.Purpose != nil {
		t.Errorf("opponent reads a face-down exile's purpose %+v; the redaction must clear it", c.Purpose)
	}
}
