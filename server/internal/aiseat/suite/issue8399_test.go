package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestAnswersForUncastCommanders8399 pins judged85's round-3 Anguished
// Unmaking window (#8399): with Swords to Plowshares also in hand and no
// opposing commander cast, the bot keeps both answers rather than exile
// an idle Chitterspitter. It passes with Config.KeepAnswersForCommanders
// and is missed with it off.
func TestAnswersForUncastCommanders8399(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-6d071756-338-s2"), func(c *heuristic.Config) { c.KeepAnswersForCommanders = false })
}

// TestResculptHeldForCommanders8399 is the #6626 known miss the same
// switch fixes: Resculpt kept off Swiftfoot Boots and Arcane Signet.
func TestResculptHeldForCommanders8399(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-0034b76e-240-s3"), func(c *heuristic.Config) { c.KeepAnswersForCommanders = false })
}
