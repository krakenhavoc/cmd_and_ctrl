package suite

import (
	"reflect"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/decisionlog"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/model"
)

// harvest_own_deck_9968_test.go — #9968: harvest writes each position
// with the decklist its seat was told, read from the log's own_deck
// record. Another seat's window gets none, and the record itself is not
// a window: it is not counted and becomes no position.

func TestHarvestGivesAPositionItsSeatsToldDeck9968(t *testing.T) {
	logDir, outDir := t.TempDir(), t.TempDir()
	const told, other = "11111111-1111-1111-1111-111111111111", "22222222-2222-2222-2222-222222222222"
	deck := []aiseat.DeckCard{
		{Name: "Diabolic Tutor", ManaValue: 4, TutorsAnyCard: true, Count: 1},
		{Name: "Swamp", Land: true, Count: 30},
	}
	own := decisionlog.Record{
		V: decisionlog.RecordVersion, Kind: decisionlog.KindOwnDeck, Game: harvestGame,
		Seat: told, SeatIndex: -1, ActiveSeat: -1, Priority: -1, OwnDeck: deck,
	}
	a := record(0, 10, model.LayerB, 2, nil, harvestMoves(), false)
	a.Seat = told
	b := record(1, 11, model.LayerB, 2, nil, harvestMoves(), false)
	b.Seat = other
	path := writeLog(t, logDir, own, a, b)

	rep, err := Harvest([]string{path}, HarvestFilter{}, outDir)
	if err != nil {
		t.Fatalf("harvest: %v", err)
	}
	if rep.Records != 2 || rep.Written != 2 {
		t.Fatalf("report %+v, want 2 records and 2 written", rep)
	}
	got, err := Load(outDir)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	seen := 0
	for _, p := range got {
		switch p.Source.Seat {
		case 0:
			seen++
			if !reflect.DeepEqual(p.OwnDeck, deck) {
				t.Errorf("the told seat's position has own_deck %+v, want %+v", p.OwnDeck, deck)
			}
		case 1:
			seen++
			if len(p.OwnDeck) != 0 {
				t.Errorf("another seat's position has own_deck %+v, want none", p.OwnDeck)
			}
		}
	}
	if seen != 2 {
		t.Fatalf("loaded %d positions of the two seats, want 2", seen)
	}
}
