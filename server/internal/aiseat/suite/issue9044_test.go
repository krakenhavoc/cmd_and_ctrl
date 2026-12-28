package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestTheDelugeIsNotCastForNine9044 is the window #9044 reports, from
// judged111's seed 11110203: on 18 life the bot cast Toxic Deluge for 9, whose
// deaths drained 6 more. The label comes from the issue, not from a blind
// judge.
func TestTheDelugeIsNotCastForNine9044(t *testing.T) {
	check7652(t, issue7652Position(t, "sweep-bcf5a610-1690-s2"), func(c *heuristic.Config) { c.JoinSweepLifeLoss = false })
}
