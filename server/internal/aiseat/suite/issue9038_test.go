package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestRemovalLetGoForAnAttackKeepsItsPick9038 pins bot246's window (seed
// 24600102, turn 9): Swords to Plowshares let go at Laurine, the Diversion
// for the attack it opens at a seat on 8 life was moved by KeepBestPick to
// another seat's Whisperwood Elemental, and the bot attacked nobody
// (Config.BestPickKeepsOpening).
func TestRemovalLetGoForAnAttackKeepsItsPick9038(t *testing.T) {
	check7652(t, issue7652Position(t, "removal-timing-975d1fb8-1772-s2"), func(c *heuristic.Config) { c.BestPickKeepsOpening = false })
}

// TestRemovalLetGoForAStackItemKeepsItsPick9038 pins the response (seed
// 24600102, turn 11): Path to Exile let go at Body of Knowledge, which a
// kicked Inscription of Abundance has fight the bot's Angelic Aberration,
// was moved to another seat's Sanguinary Priest (Config.BestPickKeepsResponse).
func TestRemovalLetGoForAStackItemKeepsItsPick9038(t *testing.T) {
	check7652(t, issue7652Position(t, "removal-timing-975d1fb8-2272-s3"), func(c *heuristic.Config) { c.BestPickKeepsResponse = false })
}
