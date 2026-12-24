package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestGraveyardFollowUpPositions pins #7643: each graveyard choice is
// priced with what it sets up or shuts off, and misses with its own switch
// off.
func TestGraveyardFollowUpPositions(t *testing.T) {
	switches := map[string]func(*heuristic.Config){
		// Winter exiles Metamorphosis Fanatic and leaves Titania to it.
		"judged-15383311-1401-s3": func(c *heuristic.Config) { c.ExilePutsByBoard, c.ExileKeepsNextPut = false, false },
		// Winter puts Carrion Grub, not a land the bot does not need.
		"judged-7bd6bdf4-1205-s2": func(c *heuristic.Config) { c.ExilePutsByBoard = false },
		// Conduit of Worlds' Dryad would bar The Eldest Reborn.
		"judged-42393ea4-1325-s2": func(c *heuristic.Config) { c.PriceCastLockout = false },
	}
	found := 0
	for _, p := range loadStrength(t) {
		off, ok := switches[p.ID]
		if !ok {
			continue
		}
		found++
		without := heuristic.DefaultConfig()
		off(&without)
		for _, r := range Run(context.Background(), []Position{p}, heuristic.New(), RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s: chose %q (%s)", r.ID, r.Label, r.Reason)
			}
		}
		for _, r := range Run(context.Background(), []Position{p}, heuristic.NewWithConfig(without), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: passes with its switch off", r.ID)
			}
		}
	}
	if found != len(switches) {
		t.Errorf("found %d of %d positions", found, len(switches))
	}
}
