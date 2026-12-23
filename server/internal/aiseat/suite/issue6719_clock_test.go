package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestRemovalAnswersWhatKillsTheBot pins #6719's two windows to the switch
// that fixes each: Loran's destroy at the Lightning Greaves on an Adeline
// two hits from 21 (Config.PriceCommanderClock), and Generous Gift not
// passed over for Garruk's Uprising with Krenko and Purphoros one
// activation from killing the bot (Config.PriceLethalTokenEngine).
func TestRemovalAnswersWhatKillsTheBot(t *testing.T) {
	for id, off := range map[string]func(*heuristic.Config){
		"judged-719e8ad8-868-s3":  func(c *heuristic.Config) { c.PriceCommanderClock = false },
		"judged-155507c1-1321-s1": func(c *heuristic.Config) { c.PriceLethalTokenEngine = false },
	} {
		var positions []Position
		for _, p := range loadStrength(t) {
			if p.ID == id {
				positions = append(positions, p)
			}
		}
		if len(positions) != 1 {
			t.Fatalf("found %d positions named %s in %s, want 1", len(positions), id, strengthDir)
		}
		cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		if r := Run(ctx, positions, cur, RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", id, r.Label)
		}
		cfg := heuristic.DefaultConfig()
		off(&cfg)
		if r := Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s: the switch is off and it still agrees; the switch is not what fixes it", id)
		}
	}
}
