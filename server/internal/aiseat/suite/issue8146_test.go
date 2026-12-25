package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestNinjutsuKeepsItsMana8146 is judged75's Orochi Soul-Reaver turn
// (seed 7575106, round 6). After Forger's Foundry, Slither Blade would
// leave three mana beside Orochi's ninjutsu {3}{B} and an unblocked
// Thieving Skydiver (judged-62e97aa1-918-s2). Today's heuristic holds
// it; with NinjutsuKeepsMana off it casts it, as in the game. The window
// before it (judged-62e97aa1-903-s2) is the guard: Forger's Foundry's
// own {U} keeps four open, so the Foundry is still cast, either way.
func TestNinjutsuKeepsItsMana8146(t *testing.T) {
	byID := map[string]Position{}
	for _, p := range loadStrength(t) {
		byID[p.ID] = p
	}
	ctx := context.Background()
	off := heuristic.DefaultConfig()
	off.NinjutsuKeepsMana = false
	for _, tc := range []struct {
		id       string
		agreeOn  bool
		agreeOff bool
	}{
		{"judged-62e97aa1-918-s2", true, false},
		{"judged-62e97aa1-903-s2", true, true},
	} {
		pos, ok := byID[tc.id]
		if !ok {
			t.Fatalf("%s is not in %s", tc.id, strengthDir)
		}
		for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
			if (r.Outcome == OutcomeAgree) != tc.agreeOn {
				t.Errorf("%s: today's heuristic chose %q (%s)", tc.id, r.Label, r.Reason)
			}
		}
		for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(off), RunOptions{}).Results {
			if (r.Outcome == OutcomeAgree) != tc.agreeOff {
				t.Errorf("%s: with NinjutsuKeepsMana off it chose %q (%s)", tc.id, r.Label, r.Reason)
			}
		}
	}
}
