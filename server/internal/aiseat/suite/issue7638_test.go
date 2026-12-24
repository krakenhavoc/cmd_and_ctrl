package suite

import (
	"context"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestAttackTriggersCountTowardTheAttack pins #7638 on two real windows:
// Edgar Markov attacks beside a declared Malakir Bloodwitch, and Scalding
// Salamander attacks the seat its trigger clears. The Salamander's frozen
// view predates its row's fires and defending_player (#7499), so the test
// sets what the catalog declares today; the suite's own copy still misses.
func TestAttackTriggersCountTowardTheAttack(t *testing.T) {
	for id, off := range map[string]func(*heuristic.Config){
		"judged-584f0a2c-1918-s3": func(c *heuristic.Config) { c.AttackPricesOwnPumps = false },
		"judged-eb7fca4d-1025-s3": func(c *heuristic.Config) { c.SweepPicksSeat = false },
	} {
		ps := loadIDs(t, id)
		// loadStrength is shared: change copies only.
		cards := slices.Clone(ps[0].Input.View.Battlefield.Cards)
		ps[0].Input.View.Battlefield.Cards = cards
		for i := range cards {
			if cards[i].Name == "Scalding Salamander" {
				pp, sweep := *cards[i].AbilityRows[0].Purpose, *cards[i].AbilityRows[0].Purpose.Sweep
				sweep.DefendingPlayer, sweep.SparesKeyword = true, "flying"
				pp.Fires, pp.Sweep = "self_attacks", &sweep
				cards[i].AbilityRows = slices.Clone(cards[i].AbilityRows)
				cards[i].AbilityRows[0].Purpose = &pp
			}
		}
		for _, on := range []bool{true, false} {
			cfg := heuristic.DefaultConfig()
			if !on {
				off(&cfg)
			}
			r := Run(context.Background(), ps, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
			if (r.Outcome == OutcomeAgree) != on {
				t.Errorf("%s: switch %v: chose %q", id, on, r.Label)
			}
		}
	}
}
