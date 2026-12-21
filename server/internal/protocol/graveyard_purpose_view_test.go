package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// graveyard_purpose_view_test.go — #7024. A graveyard card that prints a
// cast from there (flashback) carries its declared purpose, as a hand
// card does: a seat flashing back Deep Analysis read "target player draws
// two cards" as an undeclared target and aimed it at an opponent. A
// graveyard card with no such cast carries none.
func TestGraveyardFlashbackCardCarriesItsPurpose(t *testing.T) {
	g := buildActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	const deepAnalysis = "579cbd92-797f-4cdf-91ed-fca7a523eae5"
	const blasphemousAct = "7a2484a9-04fd-41a0-8224-610c1c07ed10"
	seen := map[uuid.UUID]bool{me.ID: true, them.ID: true}

	flash := game.NewCard("Deep Analysis", me.ID)
	flash.TypeLine = "Sorcery"
	flash.OracleID = deepAnalysis
	flash.KnownBy = seen
	plain := game.NewCard("Blasphemous Act", me.ID)
	plain.TypeLine = "Sorcery"
	plain.OracleID = blasphemousAct
	plain.KnownBy = seen
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(flash)
		me.Graveyard.PushTop(plain)
	})

	for _, seat := range []uuid.UUID{me.ID, them.ID} {
		v := ViewOfGameFor(g, seat.String())
		var fc, pc *CardView
		for i := range v.Seats[0].Graveyard.Cards {
			switch c := &v.Seats[0].Graveyard.Cards[i]; c.InstanceID {
			case flash.InstanceID.String():
				fc = c
			case plain.InstanceID.String():
				pc = c
			}
		}
		if fc == nil || pc == nil {
			t.Fatalf("seat %s: graveyard view is missing a card", seat)
		}
		if fc.Purpose == nil || fc.Purpose.Targets == nil || len(*fc.Purpose.Targets) == 0 || (*fc.Purpose.Targets)[0].Draws != 2 {
			t.Errorf("seat %s: graveyard Deep Analysis purpose = %+v, want its target's two draws", seat, fc.Purpose)
		}
		if pc.Purpose != nil {
			t.Errorf("seat %s: a graveyard card with no cast from there carries purpose %+v", seat, pc.Purpose)
		}
	}
}
