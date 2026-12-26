package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestYawgmothCounterIsNotRemoval8557 is judged97's 9700304 round-6
// window (#8557), carrying the target entry Yawgmoth, Thran Physician's
// row now declares: a lasting -1/-1. With Config.PriceLastingShrinks the
// counter is removal only of the Pest it kills, and the commander stays.
// Off, or with the entry stripped (the view the game was played on), the
// counter is removal of the 6/5 Covetous Dragon, as develop priced it.
func TestYawgmothCounterIsNotRemoval8557(t *testing.T) {
	const id = "judged-f4c94d59-1029-s0"
	run := func(pos Position, cfg heuristic.Config) Result {
		return Run(t.Context(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
	}
	if r := run(issue7652Position(t, id), heuristic.DefaultConfig()); r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %s (%s), want a pass or Doomed Traveler", r.Label, r.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceLastingShrinks = false
	if r := run(issue7652Position(t, id), cfg); r.Outcome != OutcomeRejectHit {
		t.Errorf("with the switch off the heuristic chose %s (%s), not the sacrifice; the switch is not what fixes it", r.Label, r.Reason)
	}
	stripped := issue7652Position(t, id)
	n := 0
	for i := range stripped.Input.View.Battlefield.Cards {
		c := &stripped.Input.View.Battlefield.Cards[i]
		if c.Name != "Yawgmoth, Thran Physician" {
			continue
		}
		for j := range c.ActivatedAbilities {
			if pv := c.ActivatedAbilities[j].Purpose; pv != nil && pv.Targets != nil {
				pv.Targets = nil
				n++
			}
		}
		for j := range c.AbilityRows {
			if pv := c.AbilityRows[j].Purpose; pv != nil && pv.Targets != nil {
				pv.Targets = nil
				n++
			}
		}
	}
	if n == 0 {
		t.Fatal("the position carries no target entry on Yawgmoth's row")
	}
	if r := run(stripped, heuristic.DefaultConfig()); r.Outcome != OutcomeRejectHit {
		t.Errorf("stripped of the entry the heuristic chose %s (%s), not the sacrifice", r.Label, r.Reason)
	}
}
