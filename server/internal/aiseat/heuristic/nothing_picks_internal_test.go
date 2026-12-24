package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// nothing_picks_internal_test.go holds what the tests of #7627's switches
// share: a strength position, changed, and what the heuristic does in it.

// odoStun is Constable Odo's stun at 2 life, with Vein Ripper on offer.
const odoStun = "judged-76e76d36-1566-s3"

// permanentNamed is the permanent called name in in's view.
func permanentNamed(t *testing.T, in *aiseat.Input, name string) *protocol.CardView {
	t.Helper()
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == name {
			return c
		}
	}
	t.Fatalf("no %s on the battlefield", name)
	return nil
}

// seatOf is the seat of player id in in's view.
func seatOf(t *testing.T, in *aiseat.Input, id string) *protocol.PlayerView {
	t.Helper()
	for i := range in.View.Seats {
		if in.View.Seats[i].ID == id {
			return &in.View.Seats[i]
		}
	}
	t.Fatalf("no seat %s", id)
	return nil
}

// switchedOff is DefaultConfig with one switch turned off.
func switchedOff(off func(*Config)) Config {
	c := DefaultConfig()
	off(&c)
	return c
}
