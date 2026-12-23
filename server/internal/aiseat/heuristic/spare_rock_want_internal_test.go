package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestASpareRockCountsTheDearestCard pins #3615 judged26's
// judged-ee83a4e5-1404-s2 (#7265): seven lands, a tapped Commander's
// Sphere and Zacama, Primal Calamity (9) in hand. The Sphere is the
// mana that casts Zacama next turn, so it is not spare and its draw does
// not clear the bar: the bot passes (it cracks the Map later in the
// turn). With the switch off the want is capped at seven, the Sphere is
// spare, and the bot sacrifices it for a card. With Zacama gone from
// the hand and Pantlaza's tax cleared the Sphere is spare again.
func TestASpareRockCountsTheDearestCard(t *testing.T) {
	in := loadStrengthPosition(t, "judged-ee83a4e5-1404-s2")
	const sphere = "Commander's Sphere: Sacrifice this artifact: Draw a card."
	chose := func(cfg Config) string {
		t.Helper()
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := chose(DefaultConfig()); got == sphere {
		t.Errorf("chose %q: Zacama in hand still wants the Sphere's mana", got)
	}
	off := DefaultConfig()
	off.SpareRockFullWant = false
	// #7276: Thought Vessel in hand holds the draw on its own switch
	// (hand_rock_next_internal_test.go).
	off.HandRockNextTurn = false
	if got := chose(off); got != sphere {
		t.Errorf("switch off: chose %q, want the old Sphere draw", got)
	}
	// The guard: with nothing in hand or the command zone above seven
	// mana (no Zacama, and Pantlaza's tax of 4 cleared), the Sphere is
	// spare and its draw is taken.
	for i := range in.View.Seats {
		if in.View.Seats[i].ID == in.Seat.String() {
			var hand []protocol.CardView
			for _, c := range in.View.Seats[i].Hand.Cards {
				if c.Name != "Zacama, Primal Calamity" {
					hand = append(hand, c)
				}
			}
			in.View.Seats[i].Hand.Cards = hand
			in.View.Seats[i].CommanderCasts = nil
		}
	}
	// #7276's two-card want (SpareRockHandNeed) is its own switch and
	// its own test (spare_rock_hand_internal_test.go); off here.
	guard := DefaultConfig()
	guard.SpareRockHandNeed = false
	if got := chose(guard); got != sphere {
		t.Errorf("no Zacama: chose %q, want the spare Sphere's draw", got)
	}
}
