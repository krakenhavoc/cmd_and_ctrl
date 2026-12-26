package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestAWideSwingKeepsTheGangItWouldBreak pins Config.WideGangBeforeBlocks
// (attack_wide_regang.go, #8497) on bad-attack-faf43732-623-s3 (bot178's
// audit, seed 178117, turn 4): Bello, Bard of the Brambles (3/3, the
// commander) and Devilish Valet would swing at a seat whose two
// first-strike Prosperous Bandits kill Bello for nothing, because the
// wide swing's model put the 2/2 Bandit on the Valet first. Today's
// heuristic keeps Bello home; with the switch off it sends it, as it did
// in the game.
func TestAWideSwingKeepsTheGangItWouldBreak(t *testing.T) {
	const id = "bad-attack-faf43732-623-s3"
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
	off.WideGangBeforeBlocks = false
	if r := Run(context.Background(), []Position{*pos}, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("%s agrees with WideGangBeforeBlocks off too; the switch is not what fixes it", r.ID)
	}
}
