package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestProbePaysLifeForTheOneDrop7495 pins the window Config.PlanPhyrexianLife
// fixes: at 40 life with one Island, the bot pays Gitaxian Probe's {U/P} with
// 2 life and keeps the Island for a held one-drop. With the switch off the
// Island pays for Probe.
func TestProbePaysLifeForTheOneDrop7495(t *testing.T) {
	check7652(t, issue7652Position(t, "phyrexian-life-52d7d8e2-52-s1"), func(c *heuristic.Config) { c.PlanPhyrexianLife = false })
}
