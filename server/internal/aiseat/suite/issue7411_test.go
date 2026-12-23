package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestTutorPicks7411Positions pins #7411's three judged38 windows, each
// with the switch that fixes it: Diabolic Tutor takes Exsanguinate (seed
// 1382003), Transmute takes Mana Drain (seed 1380902), and Dragonlord Ojutai
// takes Swords to Plowshares (seed 1381010). Ojutai's is the recapture of
// judged-07d9ad78-896-s1, whose frozen view predates the purpose on a
// look's options, so nothing there says that Rapid Hybridization gives
// back a 3/3.
func TestTutorPicks7411Positions(t *testing.T) {
	board := func(c *heuristic.Config) { c.TutorReadsBoard = false }
	off := map[string][]func(*heuristic.Config){
		"judged-2e1b3885-3335-s0": {board},
		"judged-152dd73e-834-s2":  {board},
		"judged-aa358c33-896-s1":  {board, func(c *heuristic.Config) { c.ReadLookPurposes = false }},
	}
	var positions []Position
	for _, p := range loadStrength(t) {
		if off[p.ID] != nil {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(off) {
		t.Fatalf("found %d of %d #7411 positions in %s", len(positions), len(off), strengthDir)
	}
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
	for _, p := range positions {
		for i, sw := range off[p.ID] {
			cfg := heuristic.DefaultConfig()
			sw(&cfg)
			for _, r := range Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
				if r.Outcome == OutcomeAgree {
					t.Errorf("%s: with its switch %d off it still agrees; the switch is not what fixes it", r.ID, i)
				}
			}
		}
	}
}

// TestHideawayPicks7411WithItsOptionsStamped is judged39's Evercoat Ursine
// window (seed 7390510). Its frozen view predates the purpose and rows on a
// look's options, so as captured it stays a known miss. With what the server
// sends for the three cards now, the bot, far ahead on board, hides Scrawling
// Crawler, not the Oversimplify that would exile its own creatures.
func TestHideawayPicks7411WithItsOptionsStamped(t *testing.T) {
	const id = "judged-b99ff3f4-1464-s2"
	var pos Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			// A private copy: loadStrength's positions are shared.
			own, err := LoadFile(p.path)
			if err != nil {
				t.Fatal(err)
			}
			pos = own
		}
	}
	if pos.ID != id {
		t.Fatalf("%s is not in %s", id, strengthDir)
	}
	stamped := 0
	for i := range pos.Input.View.PendingChoices {
		opts := pos.Input.View.PendingChoices[i].Options
		for j := range opts {
			switch opts[j].Name {
			case "Oversimplify":
				opts[j].Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "exile"}}
			case "Scrawling Crawler":
				opts[j].AbilityRows = []protocol.AbilityRowView{
					{Kind: "triggered", Label: "Scrawling Crawler — each player draws a card"},
					{Kind: "triggered", Label: "Scrawling Crawler — that player loses 1 life",
						Purpose: &protocol.PurposeView{Fires: "opponent_draw", DrawerLosesLife: 1}},
				}
			case "Giada, Font of Hope":
				opts[j].AbilityRows = []protocol.AbilityRowView{{Kind: "static",
					Label: "Giada, Font of Hope — each other Angel you control enters with an additional +1/+1 counter for each Angel you already control"}}
			default:
				continue
			}
			stamped++
		}
	}
	if stamped != 3 {
		t.Fatalf("stamped %d options, want 3", stamped)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.ReadLookPurposes = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Error("with ReadLookPurposes off it still agrees; the switch is not what fixes it")
		}
	}
}
