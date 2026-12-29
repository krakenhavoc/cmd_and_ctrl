package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestAetherizeIsHeldOverFactOrFiction pins #6770's judged31 window
// (Config.AttackBounceSweepsBoard): at 39 life the bot cast Fact or
// Fiction at sorcery speed with Aetherize in hand, while heuristic1 sat on
// twenty-odd creatures, most of them tokens. That board cannot kill the
// bot, but Aetherize returns it whoever it attacks, so the mana stays open
// and Fact or Fiction waits for the end step. Without the switch the hold
// needs a lethal attack and the draw is cast now, unless
// Config.EndStepDrawKeepsAnswers (#9911) holds it: Fact or Fiction would
// leave too little mana for Aetherize, so either switch alone keeps it.
func TestAetherizeIsHeldOverFactOrFiction(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-ff35719f-804-s2" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #6770 positions in %s", len(positions), strengthDir)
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
	cfg.AttackBounceSweepsBoard = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: with only AttackBounceSweepsBoard off, EndStepDrawKeepsAnswers should still hold the draw; chose %q", r.ID, r.Label)
		}
	}
	cfg.EndStepDrawKeepsAnswers = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with both switches off it still agrees; they are not what fixes it", r.ID)
		}
	}
}
