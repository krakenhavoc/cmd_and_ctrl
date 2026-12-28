package heuristic

import "testing"

// One of the 48 games from seed 9469000, turn 12: seat 3 attacks seat 0, and seat 1 paid {4} to
// take a face-down 2/2 of seat 0's out of its block of Dogged Detective.
func TestLabyrinthLeavesAnotherSeatsBlockAlone(t *testing.T) {
	recordedPrompt(t, "9469-anothers-blocker", func(c *Config) { c.CombatRemovalSparesTheirBlocker = false },
		"Remove target attacking or blocking creature from combat. targeting a face-down creature", "Pass priority")
}
