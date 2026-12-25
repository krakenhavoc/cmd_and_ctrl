package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestEndStepTokens8070 pins judged71's Demonic Covenant window (#8070):
// on eight lands, Covenant's 5/5 flier at each end step is cast ahead of
// The Master of Keys for X=5. The frozen view carries the end-step row's
// declaration as the catalog now sends it. It passes with
// Config.PriceEndStepTokens and is missed with it off.
func TestEndStepTokens8070(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-de40d82b-1776-s3"), func(c *heuristic.Config) { c.PriceEndStepTokens = false })
}
