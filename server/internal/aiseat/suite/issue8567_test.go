package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestAttackersMakeEveryKill8567 pins judged99's Vampire Demon window
// (#8567): three fliers of 29, 28 and 25 power against three open seats
// on 29, 27 and 20 go out as the assignment that kills all three, so the
// first one declared is part of it. It passes with
// Config.AssignSeparateKills and sent the 29 at the seat on 27 with it off.
func TestAttackersMakeEveryKill8567(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-bf2c29f4-1353-s1"), func(c *heuristic.Config) { c.AssignSeparateKills = false })
}
