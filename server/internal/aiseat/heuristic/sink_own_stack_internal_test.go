package heuristic

import (
	"strings"
	"testing"
)

// sink_own_stack_internal_test.go is judged50's Config.SinkWaitsOnOwnStack
// (#7584): judged-67550432-1270-s1, Ishkanah's {6}{B} drain for 1 life
// with the bot's own Temple of Malady scry on the stack, and Grist,
// Cultivate and Deluge of Doom in hand.
func TestIshkanahWaitsForTheBotsOwnScry(t *testing.T) {
	in := loadStrengthPosition(t, "judged-67550432-1270-s1")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(t.Context(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label + " — " + d.Reason
	}
	if got := pick(DefaultConfig()); !strings.HasPrefix(got, "Pass priority") {
		t.Errorf("switch on: %s; want the pass that lets the scry resolve", got)
	}
	off := DefaultConfig()
	off.SinkWaitsOnOwnStack = false
	off.PriceCountedLifeLoss = false // prices the drain at one Spider's life
	if got := pick(off); !strings.HasPrefix(got, "Ishkanah, Grafwidow: {6}{B}") {
		t.Errorf("switch off: %s; want the old drain", got)
	}
}
