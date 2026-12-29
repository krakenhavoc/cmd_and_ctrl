package decisionlog_test

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/decisionlog"
)

// own_deck_9968_test.go — #9968: a seat's told decklist is one
// own_deck record. Scan, which every window counter and the replay use,
// skips it; ScanAll returns it with the list intact.

func TestOwnDeckRecordIsOneLineScanSkips9968(t *testing.T) {
	_, g, dir := newLog(t, decisionlog.ModeAll, 0)
	seat := uuid.MustParse("bbbbbbbb-0000-0000-0000-000000000002")
	deck := []aiseat.DeckCard{
		{Name: "Diabolic Tutor", ManaValue: 4, TutorsAnyCard: true, Count: 1},
		{Name: "Swamp", Land: true, Count: 30},
	}
	g.ObserveOwnDeck(gameID, seat, deck)
	g.Observe(event(7, "B"))
	if err := g.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	path := decisionlog.Path(dir, gameID)

	windows := 0
	if err := decisionlog.Scan(path, func(r decisionlog.Record) error {
		windows++
		if r.Kind != "" || r.OwnDeck != nil {
			t.Errorf("Scan returned a non-window record: kind %q", r.Kind)
		}
		return nil
	}); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if windows != 1 {
		t.Errorf("Scan saw %d windows, want 1", windows)
	}

	var got []decisionlog.Record
	if err := decisionlog.ScanAll(path, func(r decisionlog.Record) error {
		got = append(got, r)
		return nil
	}); err != nil {
		t.Fatalf("ScanAll: %v", err)
	}
	if len(got) != 2 || got[0].Kind != decisionlog.KindOwnDeck {
		t.Fatalf("ScanAll: %d records, first kind %q; want the own_deck record first of 2", len(got), got[0].Kind)
	}
	r := got[0]
	if r.Game != gameID.String() || r.Seat != seat.String() || r.SeatIndex != -1 {
		t.Errorf("own_deck record names game %s seat %s index %d", r.Game, r.Seat, r.SeatIndex)
	}
	if !reflect.DeepEqual(r.OwnDeck, deck) {
		t.Errorf("own_deck %+v, want %+v", r.OwnDeck, deck)
	}
}
