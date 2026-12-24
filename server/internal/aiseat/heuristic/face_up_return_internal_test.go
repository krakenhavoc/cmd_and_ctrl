package heuristic

import (
	"strings"
	"testing"
)

// #7975 (data74, seed 7407301, turn 7): in its own end step with eight
// idle lands and fourteen graveyard cards, the bot passed over turning
// its face-down Den Protector up ("nothing worth doing", +1.10).
func TestDenProtectorFlipIsPricedByItsReturn(t *testing.T) {
	const id = "free-value-781de2d1-1708-s2"
	if got := helpfulPick(t, id, DefaultConfig()); !strings.HasPrefix(got, "Turn face up {1}{G}") {
		t.Errorf("switch on: %s; want Den Protector turned face up", got)
	}
	off := DefaultConfig()
	off.PriceFaceUpReturns = false
	if got := helpfulPick(t, id, off); !strings.HasPrefix(got, "Pass priority") {
		t.Errorf("switch off: %s; want the old pass", got)
	}
}

// Guard: an empty graveyard returns nothing, so the flip keeps its flat
// price.
func TestFaceUpReturnNeedsAGraveyardCard(t *testing.T) {
	in := loadStrengthPosition(t, "free-value-781de2d1-1708-s2")
	for i := range in.View.Seats {
		if in.View.Seats[i].ID == in.Seat.String() {
			in.View.Seats[i].Graveyard.Cards = nil
			in.View.Seats[i].Graveyard.Count = 0
		}
	}
	on := map[int]float64{}
	for _, r := range NewWithConfig(DefaultConfig()).Rank(t.Context(), in) {
		on[r.Index] = r.Value
	}
	off := DefaultConfig()
	off.PriceFaceUpReturns = false
	for _, r := range NewWithConfig(off).Rank(t.Context(), in) {
		if on[r.Index] != r.Value {
			t.Errorf("%s: %.2f with the switch, %.2f without, want the same on an empty graveyard", in.Moves[r.Index].Label, on[r.Index], r.Value)
		}
	}
}
