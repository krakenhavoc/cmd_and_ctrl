package heuristic

import "testing"

// Seed 9420020, turn 7: Mycoloth on the stack, as the server sends it with
// its upkeep row's purpose, and four 2/2 Wolf tokens out.
func TestMycolothEatsTheWolvesWindow(t *testing.T) {
	recordedPrompt(t, "9419-mycoloth-four-wolves", func(c *Config) { c.DevourCountsCounterRows = false },
		"choose nothing", "sacrifice Wolf Wolf Wolf Wolf")
}
