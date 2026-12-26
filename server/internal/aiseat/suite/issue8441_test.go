package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestSweepOwnDeathLoss8441 pins judged89's Toxic Deluge window (#8441):
// on 8 life with its own Life Insurance and a lethal 12/12 flier, the bot
// does not cast the Deluge for 6, whose deaths take the rest of its life.
// It passes with Config.PriceSweepOwnDeathLoss and is missed with it off.
func TestSweepOwnDeathLoss8441(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-aceed8cf-2444-s2"), func(c *heuristic.Config) { c.PriceSweepOwnDeathLoss = false })
}
