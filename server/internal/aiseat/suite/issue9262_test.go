package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestSeenCardPositions9262 pins #9262's hand-built windows: a creature
// waits out a Wrath of God the bot has seen (Config.CastReadsSeenWipe),
// Teferi's Protection is held up against it and not against a hand seen
// without one (Config.ShieldHoldReadsSeenWipe), and a Bear stays home from
// a kill a seen Holy Day stops (Config.AttackReadsSeenFog). Each is missed
// with its switch off.
func TestSeenCardPositions9262(t *testing.T) {
	for id, off := range map[string]func(*heuristic.Config){
		"look13-seen-wrath-cast-s0":   func(c *heuristic.Config) { c.CastReadsSeenWipe = false },
		"look13-seen-wrath-shield-s0": func(c *heuristic.Config) { c.ShieldHoldReadsSeenWipe, c.CastReadsSeenWipe = false, false },
		"look13-seen-hand-no-wipe-s0": func(c *heuristic.Config) { c.ShieldHoldReadsSeenWipe = false },
		"look13-seen-holy-day-s0":     func(c *heuristic.Config) { c.AttackReadsSeenFog = false },
	} {
		check7652(t, issue7652Position(t, id), off)
	}
}
