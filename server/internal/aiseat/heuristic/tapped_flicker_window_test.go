package heuristic

import "testing"

// Seed 12012506, a Two-Headed Giant table, turns 6 and 7: the bot spent its
// spare mana exiling its teammate's Storm Crow token for good.
func TestDisplacerSparesTheTeammatesStormCrow(t *testing.T) {
	off := func(c *Config) { c.TappedFlickers = false }
	recordedPrompt(t, "9691-storm-crow-turn-6", off, "targeting Storm Crow", "Pass priority")
	recordedPrompt(t, "9691-storm-crow-turn-7", off, "targeting Storm Crow", "Pass priority")
}
