package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestLookPicks7147Positions pins two of #7147's look windows, each with the
// switch that fixes it. The windows predate the purpose, ability rows and
// legal targets on a look's options, so #7623 gave their frozen views what
// the server sends for those cards today:
//
//   - Dig Through Time takes Thermo-Alchemist over Reliquary Tower, which
//     reading its rows (ReadLookPurposes) does;
//   - Dragonlord Ojutai takes Stroke of Midnight over Welcoming Vampire,
//     which LookWantsAnswer adds.
func TestLookPicks7147Positions(t *testing.T) {
	off := map[string]func(*heuristic.Config){
		"judged-8faad35d-1174-s1": func(c *heuristic.Config) { c.ReadLookPurposes = false },
		"judged-879cd731-1569-s1": func(c *heuristic.Config) { c.LookWantsAnswer = false },
	}
	for id, sw := range off {
		p := loadIDs(t, id)
		for _, on := range []bool{true, false} {
			cfg := heuristic.DefaultConfig()
			if !on {
				sw(&cfg)
			}
			r := Run(context.Background(), p, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
			if (r.Outcome == OutcomeAgree) != on {
				t.Errorf("%s: switch %v: chose %q (%s)", id, on, r.Label, r.Reason)
			}
		}
	}
}
