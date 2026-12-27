package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestSaverKeepsHerTapShortOfAKill8610 pins judged102's two windows
// (#8610): on the bot's own turn, after attackers, Mother of Runes was
// tapped to give a 1/1 Human protection from the one colour that could
// block it, 1 damage at a seat on 40. With
// Config.SaverEvasionNeedsKill the bot passes and keeps her tap for the
// turn cycle; off, it taps her as develop did.
func TestSaverKeepsHerTapShortOfAKill8610(t *testing.T) {
	for _, id := range []string{"judged-d034b373-1715-s3", "judged-0b2042b5-571-s0"} {
		check7652(t, issue7652Position(t, id), func(c *heuristic.Config) { c.SaverEvasionNeedsKill = false })
	}
}
