package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestCommanderBeforeWhatItMakesBetterPositions pins #6659's last judged
// windows (heuristic/plan_discount.go): Goreclaw, Terror of Qal Sisma
// before the creatures its discount pays for (Config.PlanCastDiscounts),
// and Tatyova, Benthic Druid before the land and Wurmcoil Engine
// (Config.PlanLandfallTwoTurns). The two Goreclaw views carry the
// cast_discount a live view sends, added to the frozen ones.
func TestCommanderBeforeWhatItMakesBetterPositions(t *testing.T) {
	off := map[string]func(*heuristic.Config){
		"judged-84c081bf-405-s1": func(c *heuristic.Config) { c.PlanCastDiscounts = false },
		"judged-7797184a-450-s0": func(c *heuristic.Config) { c.PlanCastDiscounts = false },
		"judged-29aa56f7-757-s1": func(c *heuristic.Config) { c.PlanLandfallTwoTurns = false },
	}
	seen := 0
	for _, p := range loadStrength(t) {
		turnOff := off[p.ID]
		if turnOff == nil {
			continue
		}
		seen++
		run := func(cfg heuristic.Config) Result {
			return Run(context.Background(), []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
		}
		if r := run(heuristic.DefaultConfig()); r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", p.ID, r.Label, r.Reason)
		}
		cfg := heuristic.DefaultConfig()
		turnOff(&cfg)
		if r := run(cfg); r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; the switch is not what fixes it", p.ID)
		}
	}
	if seen != len(off) {
		t.Errorf("found %d of #6659's %d positions in %s", seen, len(off), strengthDir)
	}
}
