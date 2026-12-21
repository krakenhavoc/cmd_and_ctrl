package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestSacrificeUnderExilePositions pins #6850's two mined windows: an
// opponent's exile on the stack at the bot's creature, and an outlet
// that sacrifices that creature on offer. Wurmcoil Engine under Path to
// Exile goes to Carrion Feeder (its Wurms are kept); Syr Konrad under
// Utter End goes to Phyrexian Tower, a mana outlet the mana-only rule
// used to pass. Today's heuristic sacrifices in both; with
// Config.SacrificeExiledAnyway off it lets the exile resolve.
func TestSacrificeUnderExilePositions(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"sacrifice-exiled-1da23e27-549-s1": true, "sacrifice-exiled-4349de2a-1480-s3": true}
	var positions []Position
	for _, p := range all {
		if want[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(want) {
		t.Fatalf("found %d #6850 positions in %s", len(positions), strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.SacrificeExiledAnyway = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with SacrificeExiledAnyway off it still agrees; it is not what fixes it", r.ID)
		}
	}
}
