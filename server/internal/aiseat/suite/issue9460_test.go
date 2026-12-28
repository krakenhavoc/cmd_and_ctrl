package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestKillerServiceEndStepRhino9460 pins judged116's Killer Service window
// (#9460): on three Forests in round 3, Killer Service (three Food, then a
// 4/4 Rhino at each end step) is cast ahead of a face-down Root Elemental.
// The frozen view carries the end-step row's declaration as the catalog
// now sends it. It passes with Config.PriceEndStepTokens and is missed
// with it off.
func TestKillerServiceEndStepRhino9460(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-6dadc17c-409-s0"), func(c *heuristic.Config) { c.PriceEndStepTokens = false })
}
