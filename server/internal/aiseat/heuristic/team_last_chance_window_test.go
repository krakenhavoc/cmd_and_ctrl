package heuristic

import "testing"

// Seed 9510060, turn 10: a team on 6 life with 26 power attacking 15 life
// and about 28 power to come back at it kept its last flier home.
func TestTheLastChanceSwingSendsMalcolm(t *testing.T) {
	off := func(c *Config) { c.TeamLastChance = false }
	recordedPrompt(t, "9575-malcolm-stays-home", off, "Pass priority", "with Malcolm, Keen-Eyed Navigator")
}
