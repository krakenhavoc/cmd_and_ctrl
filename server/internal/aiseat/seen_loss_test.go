package aiseat_test

import (
	"maps"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestSeenLossBySourceCountsTheLastRoundOutsideCombat (#10034): at a table
// of four on turn 10 the last round is turns 7 to 10. A life loss and
// noncombat damage at the seat count by their card; combat damage, a loss
// at another seat, a gain, a loss with no card and turn 6 don't.
func TestSeenLossBySourceCountsTheLastRoundOutsideCombat(t *testing.T) {
	zero, one := 0, 1
	v := &protocol.GameView{Turn: protocol.TurnView{Seq: 10}}
	for i := 0; i < 4; i++ {
		v.Seats = append(v.Seats, protocol.PlayerView{Seat: i})
	}
	v.Log = []protocol.LogEvent{
		{Kind: protocol.LogLife, Turn: 6, Seat: 0, CardID: "bats", Amount: -1},
		{Kind: protocol.LogLife, Turn: 7, Seat: 0, CardID: "bats", Amount: -1},
		{Kind: protocol.LogDamage, Turn: 8, Seat: 2, TargetSeat: &zero, CardID: "tremors", Amount: 2},
		{Kind: protocol.LogDamage, Turn: 8, Seat: 2, TargetSeat: &zero, CardID: "bear", Amount: 3, Combat: true},
		{Kind: protocol.LogLife, Turn: 9, Seat: 1, CardID: "bats", Amount: -1},
		{Kind: protocol.LogDamage, Turn: 9, Seat: 2, TargetSeat: &one, CardID: "tremors", Amount: 2},
		{Kind: protocol.LogLife, Turn: 9, Seat: 0, CardID: "bats", Amount: 2},
		{Kind: protocol.LogLife, Turn: 10, Seat: 0, Amount: -4},
		{Kind: protocol.LogLife, Turn: 10, Seat: 0, CardID: "bats", Amount: -1},
	}
	want := map[string]int{"bats": 2, "tremors": 2}
	if got := aiseat.SeenLossBySource(v, 0); !maps.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	// With a seat out, the round is three turns: 8 to 10.
	v.Seats[3].Eliminated = true
	want = map[string]int{"bats": 1, "tremors": 2}
	if got := aiseat.SeenLossBySource(v, 0); !maps.Equal(got, want) {
		t.Fatalf("three seats: got %v, want %v", got, want)
	}
}
