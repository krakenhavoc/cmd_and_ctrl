package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestBlockKillTheAttackerCanSaveIsNoKill pins #6701's last window
// (Config.BlockKillSaves): Teysa Karlov attacks beside Selfless Spirit,
// whose sacrifice makes her indestructible for free, so the bot trades
// its Thopter for the Spirit instead of double-blocking Teysa with
// Master of Etherium.
func TestBlockKillTheAttackerCanSaveIsNoKill(t *testing.T) {
	const id = "judged-8b0e9057-535-s1"
	all := loadStrength(t)
	var positions []Position
	for _, p := range all {
		if p.ID == id {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("%s not found in %s", id, strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if r := Run(ctx, positions, cur, RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.BlockKillSaves = false
	// #7140's Config.BlockSpendsCheapest charges the double block on
	// Teysa the Master of Etherium her damage would kill, not the
	// Thopter, which also sends the Thopter to the Spirit; it is off here
	// so the test still isolates this switch.
	cfg.BlockSpendsCheapest = false
	if r := Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("with BlockKillSaves off it still agrees; the switch is not what fixes it")
	}
}
