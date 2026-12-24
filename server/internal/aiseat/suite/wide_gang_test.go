package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestAWideSwingSeesTheGolemsGang pins Config.WideFindsGangKill
// (attack_wide_gang.go) on bad-attack-f8d1e278-2549-s0 (data75, seed
// 7575205, round 14): with Rumbleweed declared, the wide swing added
// Yuma, Proud Protector at a seat whose two first-strike Golems kill it
// for nothing. Today's heuristic keeps Yuma home; with the switch off it
// sends Yuma, as it did in the game.
func TestAWideSwingSeesTheGolemsGang(t *testing.T) {
	const id = "bad-attack-f8d1e278-2549-s0"
	var pos *Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			pos = &p
			break
		}
	}
	if pos == nil {
		t.Fatalf("no %s in %s", id, strengthDir)
	}
	if r := Run(context.Background(), []Position{*pos}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
	}
	off := heuristic.DefaultConfig()
	off.WideFindsGangKill = false
	if r := Run(context.Background(), []Position{*pos}, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("%s agrees with WideFindsGangKill off too; the switch is not what fixes it", r.ID)
	}
}
