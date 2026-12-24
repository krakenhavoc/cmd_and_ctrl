package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestALandSearchReadsWhatTheLandsManaDoes pins #7343's last windows:
// Shrine of the Forsaken Gods for a colourless hand, a black source that
// enters untapped over Foreboding Ruins, and a Plains for Kaust's {R/W}.
// Config.SearchReadsLandMana fixes those three. The fourth, Cactus
// Preserve over Dunes of the Dead, passes on what the search option's
// derived row now says it makes (produces_now).
func TestALandSearchReadsWhatTheLandsManaDoes(t *testing.T) {
	bySwitch := map[string]bool{
		"judged-28468979-2258-s2": true,
		"judged-b07b72d9-545-s2":  true,
		"judged-544f4de2-1304-s0": true,
		"judged-69a7f8ae-611-s0":  false,
	}
	var positions []Position
	for _, p := range loadStrength(t) {
		if _, ok := bySwitch[p.ID]; ok {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(bySwitch) {
		t.Fatalf("found %d of %d #7343 positions in %s", len(positions), len(bySwitch), strengthDir)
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
	cfg.SearchReadsLandMana = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if bySwitch[r.ID] == (r.Outcome == OutcomeAgree) {
			t.Errorf("%s: with the switch off it chose %q", r.ID, r.Label)
		}
	}
}
