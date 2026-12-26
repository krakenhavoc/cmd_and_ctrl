package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestEndStepDiscover8388 pins judged85's Chimil, the Inner Sun window
// (#8388): on eight lands, Chimil's discover 5 at each end step is cast
// ahead of Deeproot Historian. The frozen view carries the end-step row's
// declaration as the catalog now sends it. It passes with
// Config.PriceEndStepDiscover and is missed with it off.
func TestEndStepDiscover8388(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-3b917461-1910-s1"), func(c *heuristic.Config) { c.PriceEndStepDiscover = false })
}
