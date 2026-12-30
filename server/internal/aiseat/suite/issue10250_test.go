package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestRockHoldsAColourPosition10250 pins #10250's window: with every land
// tapped, Commander's Sphere is the only source of Pongify's {U} beside
// Thought Vessel's {C}, so the bot keeps it rather than sacrifice it for
// a card. With Config.SpareRockHoldsInstants off it draws, as the logged
// game did.
func TestRockHoldsAColourPosition10250(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-09525113-2925-s1"),
		func(c *heuristic.Config) { c.SpareRockHoldsInstants = false })
}
