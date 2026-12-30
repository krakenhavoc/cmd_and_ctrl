package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestSeenCardPositions9457 pins #9457's hand-built windows: a Bear stays
// home from a kill a seen Swords to Plowshares stops
// (Config.AttackReadsSeenRemoval), from one a seen Restoration Angel
// blocks (Config.AttackReadsSeenFlash), and from a two-turn race whose
// damage this turn a seen Holy Day prevents (Config.RaceReadsSeenFog).
// A fourth (#9967) has the Bear stay home from a race a seen Swords
// takes the Giant out of (Config.AttackPlansReadSeenRemoval). A fifth
// (#9967 window 2) has the Bear stay home from an "undefended" attack
// into a seen Holy Day (Config.AttackPriceReadsSeenFog). Each is missed
// with its switch off.
func TestSeenCardPositions9457(t *testing.T) {
	for id, off := range map[string]func(*heuristic.Config){
		"look23-seen-swords-s0":      func(c *heuristic.Config) { c.AttackReadsSeenRemoval = false },
		"look23-seen-flash-angel-s0": func(c *heuristic.Config) { c.AttackReadsSeenFlash = false },
		"look23-seen-fog-race-s0":    func(c *heuristic.Config) { c.RaceReadsSeenFog = false },
		// #9967: the race reads the seen Swords too.
		"look23-seen-swords-race-s0": func(c *heuristic.Config) { c.AttackPlansReadSeenRemoval = false },
		// #9967 window 2: the attack price reads the seen fog.
		"look39-seen-fog-attack-s0": func(c *heuristic.Config) { c.AttackPriceReadsSeenFog = false },
	} {
		check7652(t, issue7652Position(t, id), off)
	}
}
