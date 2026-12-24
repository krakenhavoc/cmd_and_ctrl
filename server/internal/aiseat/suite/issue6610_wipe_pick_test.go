package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestTutorTakesTheWipeSyrKonradKillsWith pins #6610's Demonic Tutor
// window (Config.TutorSeesWipeKills): Damnation's eight deaths deal 8 to
// each opponent through the bot's Syr Konrad, the Grim, against a seat on
// 7. Answered as judged with the switch, missed without it.
func TestTutorTakesTheWipeSyrKonradKillsWith(t *testing.T) {
	positions := loadIDs(t, "judged-ea817602-1673-s2")
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.TutorSeesWipeKills = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with TutorSeesWipeKills off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
