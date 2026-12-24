package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestSwordsBeforeTheLockedTurnPosition pins #6696's
// Config.ActBeforeLockedTurn on judged-ef05687d-1492-s1 (judged38): the bot
// is at 15 life facing 19 flying power, with Dragonlord Dromoka stopping
// its spells in that opponent's turn. The frozen view's Dromoka carries
// locks_opponents_on_your_turn, as a live view does since #6696. Today's
// heuristic casts Swords to Plowshares at the 9/9 Korvold; with the switch
// off it holds the card, the judged miss.
func TestSwordsBeforeTheLockedTurnPosition(t *testing.T) {
	const id = "judged-ef05687d-1492-s1"
	all := loadStrength(t)
	var positions []Position
	for _, p := range all {
		if p.ID == id {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d positions named %s in %s", len(positions), id, strengthDir)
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
	cfg.ActBeforeLockedTurn = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with ActBeforeLockedTurn off it still agrees (%q); the switch is not what fixes it", r.ID, r.Label)
		}
	}
}
