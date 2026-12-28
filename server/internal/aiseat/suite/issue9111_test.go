package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestFaceUpTimingPositions9111 pins the two halves of #9111 (bot250's
// audit). In the bot's own upkeep, a turn-face-up paid in mana waits for
// the main phase (Config.FaceUpWaitsForMain): Titania and Yedora were
// turned up before the draw. At the end step before its turn, the flip
// takes the leftover mana (Config.LeftoverFaceUp): Ainok Survivalist's
// megamorph and Body of Knowledge stayed face down with six sources
// untapped.
func TestFaceUpTimingPositions9111(t *testing.T) {
	check7652(t, issue7652Position(t, "face-up-timing-04e9468f-1683-s1"), func(c *heuristic.Config) { c.FaceUpWaitsForMain = false })
	check7652(t, issue7652Position(t, "face-up-timing-a8c43166-2690-s2"), func(c *heuristic.Config) { c.LeftoverFaceUp = false })
}
