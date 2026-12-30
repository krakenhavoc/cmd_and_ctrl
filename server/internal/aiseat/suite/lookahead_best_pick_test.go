package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestLookaheadReadsBestPickPosition pins judged141's window (#10160)
// under the lookahead (`heuristic-lookahead`, #10203): on 8 life with no
// creature, across from an 8/8 flying Wan Shi Tong, the plan's Assassin's
// Trophy line names a tapped Dragonlord Ojutai and atBestPick moves it to
// Wan Shi Tong. With Config.LookaheadReadsBestPick the forecast reads
// that pick, and the Trophy is cast at Wan Shi Tong as it is with the
// lookahead off. Without it, the forecast reads the Ojutai, marks the
// line down, and the plan casts Kiora and holds the Trophy up.
func TestLookaheadReadsBestPickPosition(t *testing.T) {
	const want = "Cast Assassin's Trophy targeting Wan Shi Tong, Librarian"
	for _, tc := range []struct {
		name string
		on   bool
	}{{"switch on", true}, {"switch off", false}} {
		pos := issue7652Position(t, "judged-ebcc847c-1763-s2")
		cfg := heuristic.LookaheadConfig()
		cfg.LookaheadReadsBestPick = tc.on
		r := Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
		if got := r.Label == want; got != tc.on {
			t.Errorf("%s: chose %s (%s); want the Trophy at Wan Shi Tong: %v", tc.name, r.Label, r.Reason, tc.on)
		}
	}
}
