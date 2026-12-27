package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestATramplerKillsElspethPastHerSoldiers9180 pins seed 9100100, round 6
// (Config.TramplersKillWalkers): Kalonian Hydra at Elspeth, Sun's Champion
// on 4 behind three 1/1s, not at her controller on an attrition plan.
func TestATramplerKillsElspethPastHerSoldiers9180(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-56f760f3-1124-s0"), func(c *heuristic.Config) { c.TramplersKillWalkers = false })
}
