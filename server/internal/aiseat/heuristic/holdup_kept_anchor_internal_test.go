package heuristic

import (
	"strings"
	"testing"
)

const ruinsToTop = "Academy Ruins: {1}{U}, {T}: Put target artifact card from your graveyard on top of your library. targeting Ornithopter of Paradise"

// TestHoldUpWeighsTheRiftPastAetherize is #10328's window (look45, seed
// 4545301, round 9, seq 1870): mono-blue-artifacts on 6 life holds
// Cyclonic Rift's overload with 9 mana open. Academy Ruins would leave 6,
// keeping only Aetherize's 4, and develop activated it.
func TestHoldUpWeighsTheRiftPastAetherize(t *testing.T) {
	in := loadWindow(t, "10328-rift-held-ruins")
	got := decideLabel(t, DefaultConfig(), in)
	if got == ruinsToTop || strings.HasPrefix(got, "Academy Ruins:") || strings.HasPrefix(got, "Mind Stone: {1}") {
		t.Fatalf("chose %q, which spends the held Rift's mana", got)
	}
	off := DefaultConfig()
	off.HoldUpWeighsEveryAnchor = false
	if got := decideLabel(t, off, in); got != ruinsToTop {
		t.Errorf("switch off: chose %q, want %q as before", got, ruinsToTop)
	}
}

// TestHoldUpKeptAnchorStillKeepsALineThatKeepsEverything: with the Rift
// gone from hand, the only hold left is Aetherize, whose mana the Ruins
// line keeps open, so the line goes as it did.
func TestHoldUpKeptAnchorStillKeepsALineThatKeepsEverything(t *testing.T) {
	in := loadWindow(t, "10328-rift-held-ruins")
	for i := range in.View.Seats {
		hand := &in.View.Seats[i].Hand
		kept := hand.Cards[:0]
		for _, c := range hand.Cards {
			if c.Name != "Cyclonic Rift" {
				kept = append(kept, c)
			}
		}
		hand.Cards = kept
	}
	moves := in.Moves[:0]
	for _, m := range in.Moves {
		if !strings.HasPrefix(m.Label, "Cast Cyclonic Rift") {
			moves = append(moves, m)
		}
	}
	in.Moves = moves
	on, off := DefaultConfig(), DefaultConfig()
	off.HoldUpWeighsEveryAnchor = false
	if a, b := decideLabel(t, on, in), decideLabel(t, off, in); a != b {
		t.Errorf("without the Rift: chose %q, want %q as with the switch off", a, b)
	}
}
