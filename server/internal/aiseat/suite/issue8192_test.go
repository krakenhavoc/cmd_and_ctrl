package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestDeathGrantOnTheCheapestHost8192 is judged76's Clavileño attack
// (seed 7676305, round 4). Clavileño's trigger grants an attacking
// Vampire "when this creature dies, draw a card and create a 4/3 flier",
// and Viscera Seer can sacrifice itself at will (judged-516c6d6a-538-s3).
// Today's heuristic puts the grant on the Seer; with DeathGrantOnCheapest
// off it goes on the commander, as in the game. judged24's
// judged-29098c95-1339-s2 is the same miss on another board, a known miss
// until now. judged22's
// judged-b6ea36f1-977-s3 is the guard: Master of Dark Rites can sacrifice
// only another creature, so the grant goes on the Vampire token it can
// take, not on Master itself (Mavren Fein, the pick with the switch off,
// is accepted too).
func TestDeathGrantOnTheCheapestHost8192(t *testing.T) {
	byID := map[string]Position{}
	for _, p := range loadStrength(t) {
		byID[p.ID] = p
	}
	ctx := context.Background()
	off := heuristic.DefaultConfig()
	off.DeathGrantOnCheapest = false
	for _, tc := range []struct {
		id       string
		wantOn   string
		agreeOff bool
	}{
		{"judged-516c6d6a-538-s3", "target attacking Vampire that isn't a Demon targeting Viscera Seer", false},
		{"judged-29098c95-1339-s2", "target attacking Vampire that isn't a Demon targeting Viscera Seer", false},
		{"judged-b6ea36f1-977-s3", "target attacking Vampire that isn't a Demon targeting Vampire", true},
	} {
		pos, ok := byID[tc.id]
		if !ok {
			t.Fatalf("%s is not in %s", tc.id, strengthDir)
		}
		for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
			if r.Outcome != OutcomeAgree || r.Label != tc.wantOn {
				t.Errorf("%s: today's heuristic chose %q (%s), want %q", tc.id, r.Label, r.Reason, tc.wantOn)
			}
		}
		for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(off), RunOptions{}).Results {
			if (r.Outcome == OutcomeAgree) != tc.agreeOff {
				t.Errorf("%s: with DeathGrantOnCheapest off it chose %q (%s)", tc.id, r.Label, r.Reason)
			}
		}
	}
}
