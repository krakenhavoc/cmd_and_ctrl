package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestLookPicks7623Positions pins two of #7623's look windows. They predate
// the purpose, ability rows and legal targets on a look's options, so their
// frozen views were given what the server sends for those cards today.
//
//   - Dragonlord Ojutai takes Pongify for the Aurelia that kills the bot in
//     three more hits (Config.LookPicksPriceAnswers).
//   - Dig Through Time takes Rapid Hybridization, priced by the Sheoldred,
//     the Apocalypse it removes. Either look switch is enough. Negate comes
//     with it because the 12 pairs offered leave out Rapid Hybridization
//     with Treasure Cruise: the bot still does not see that Sheoldred makes
//     each draw cost 2 life.
func TestLookPicks7623Positions(t *testing.T) {
	for id, off := range map[string]func(*heuristic.Config){
		"judged-391e1346-1611-s3": func(c *heuristic.Config) { c.LookPicksPriceAnswers = false },
		"judged-85ef7b58-1866-s3": func(c *heuristic.Config) { c.LookPicksPriceAnswers, c.LookWantsAnswer = false, false },
	} {
		p := loadIDs(t, id)
		for _, on := range []bool{true, false} {
			cfg := heuristic.DefaultConfig()
			if !on {
				off(&cfg)
			}
			r := Run(context.Background(), p, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
			if (r.Outcome == OutcomeAgree) != on {
				t.Errorf("%s: switch %v: chose %q (%s)", id, on, r.Label, r.Reason)
			}
		}
	}
}
