package heuristic

import (
	"strings"
	"testing"
)

// recordedPrompt replays testdata/file with the switch off and on, and
// checks what each chooses by the end of the answer's label.
func recordedPrompt(t *testing.T, file string, off func(*Config), was, want string) {
	t.Helper()
	in := loadTestdataInput(t, "testdata/"+file+".json.gz")
	if got := windowPick(t, in, off); !strings.HasSuffix(got, was) {
		t.Errorf("with the switch off chose %q, want %q", got, was)
	}
	if got := windowPick(t, in, nil); !strings.HasSuffix(got, want) {
		t.Errorf("chose %q, want %q", got, want)
	}
}

// Seed 9410000, turn 7: the bot's hand is empty. Seed 9410001, turn 11: it
// holds an Elvish Mystic to discard and six open lands, so it still pays.
func TestJumpStartPaymentWindows(t *testing.T) {
	off := func(c *Config) { c.EnergyBuysUsableJumpStart = false }
	recordedPrompt(t, "9416-jump-start-empty-hand", off, "pay {E}{E}", "decline")
	recordedPrompt(t, "9416-jump-start-with-a-discard", off, "pay {E}{E}", "pay {E}{E}")
}
