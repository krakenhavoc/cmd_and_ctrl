package testsr

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// manland_empty_when_test.go pins #7802 (#3615 data66): a land whose row
// only makes it a creature until end of turn declares #7613's
// EmptyWithoutCombat, so the bot doesn't animate it when the creature can
// neither attack nor block (tapped, just played, after combat, or a
// creature already). In seed 7970103, turn 9, the bot animated a tapped
// Raging Ravine it had just played three times.
func TestUntilEndOfTurnManlandsDeclareWithoutCombat(t *testing.T) {
	for _, tc := range []struct{ name, oracle string }{
		{"Raging Ravine", "8d38194e-b607-4ff4-9c19-0e8636d463bf"},
		{"Hive of the Eye Tyrant", "d17163d4-dd43-4de6-b7cf-576448160b7f"},
		{"Lavaclaw Reaches", "340de307-982a-4b26-9dc0-99113dc766cd"},
		{"Svogthos, the Restless Tomb", "a34a70b8-02e5-4e8c-a9e7-b21c5a11dddf"},
		{"The Magical City, New", "72516e21-c236-40dc-a2b0-0161ce0d0255"},
		{"The Goblin Sparring Grounds", "20f917f4-4430-4d91-8b31-8473a8f0baea"},
	} {
		spec, ok := effects.Lookup(tc.oracle)
		if !ok || spec.Name != tc.name {
			t.Fatalf("%s: spec = %q, %v", tc.name, spec.Name, ok)
		}
		found := 0
		for _, a := range spec.Activated {
			if !a.Purpose.Answers.Has(game.AnswerAnimate) {
				continue
			}
			found++
			if !strings.Contains(strings.ToLower(a.Label), "until end of turn") {
				t.Errorf("%s: the animate row %q has no 'until end of turn'", tc.name, a.Label)
			}
			if a.Purpose.EmptyWhen != game.EmptyWithoutCombat {
				t.Errorf("%s: the animate row declares EmptyWhen %q, want %q", tc.name, a.Purpose.EmptyWhen, game.EmptyWithoutCombat)
			}
		}
		if found != 1 {
			t.Errorf("%s: %d animate rows, want 1", tc.name, found)
		}
	}
}
