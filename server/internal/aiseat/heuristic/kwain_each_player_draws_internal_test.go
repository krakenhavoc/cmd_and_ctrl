package heuristic

import (
	"strings"
	"testing"
)

// TestKwainIsNotTappedForEachPlayersCard pins judged-1ba17e34-508-s3
// (#8310): with its row's each_player_draws declared, Kwain's tap in an
// opponent's end step is priced as Temple Bell's is (#7764), a card for
// each of three opponents, and the bot passes. With the switch off it
// takes the flat activation price, as before.
func TestKwainIsNotTappedForEachPlayersCard(t *testing.T) {
	in := loadStrengthPosition(t, "judged-1ba17e34-508-s3")
	if got := chosenLabel(t, DefaultConfig(), in); strings.HasPrefix(got, "Kwain") {
		t.Errorf("on: chose %q, want a pass", got)
	}
	off := DefaultConfig()
	off.PriceFixedSymmetricDraws = false
	if got := chosenLabel(t, off, in); !strings.HasPrefix(got, "Kwain") {
		t.Errorf("without PriceFixedSymmetricDraws: chose %q, want the old tap", got)
	}
}
