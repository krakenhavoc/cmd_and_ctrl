package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestBlockCountsTheBurnPosition pins #7637's Purphoros window: Gray
// Merchant chumps because Krenko's next four Goblins burn for 12
// (Config.BlockCountsEnterBurn).
func TestBlockCountsTheBurnPosition(t *testing.T) {
	const id = "judged-f7b54caf-1659-s1"
	for _, p := range loadStrength(t) {
		if p.ID != id {
			continue
		}
		for _, on := range []bool{true, false} {
			cfg := heuristic.DefaultConfig()
			cfg.BlockCountsEnterBurn = on
			r := Run(context.Background(), []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
			if (r.Outcome == OutcomeAgree) != on {
				t.Errorf("switch %v: chose %q (%s)", on, r.Label, r.Reason)
			}
		}
		return
	}
	t.Fatalf("%s not found", id)
}

// TestBloodghastPositionOnTodaysRow is judged-21452f36-1882-s1 with the
// purpose Bloodghast's trigger carries on a live view now. The frozen view
// predates it, so the position itself stays a known miss.
func TestBloodghastPositionOnTodaysRow(t *testing.T) {
	const id = "judged-21452f36-1882-s1"
	path := ""
	for _, p := range loadStrength(t) {
		if p.ID == id {
			path = p.path
		}
	}
	if path == "" {
		t.Fatalf("%s not found", id)
	}
	p, err := LoadFile(path) // its own copy: the shared one is read-only
	if err != nil {
		t.Fatal(err)
	}
	stamped := 0
	cards := p.Input.View.Battlefield.Cards
	for i := range cards {
		if cards[i].Name != "Bloodghast" {
			continue
		}
		for j := range cards[i].AbilityRows {
			if r := &cards[i].AbilityRows[j]; r.Kind == "triggered" {
				r.Purpose = &protocol.PurposeView{ReturnsSource: "battlefield"}
				stamped++
			}
		}
	}
	if stamped != 1 {
		t.Fatalf("stamped %d rows, want Bloodghast's one trigger", stamped)
	}
	for _, on := range []bool{true, false} {
		cfg := heuristic.DefaultConfig()
		cfg.BlockKillReturns = on
		r := Run(context.Background(), []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
		if (r.Outcome == OutcomeAgree) != on {
			t.Errorf("switch %v: chose %q (%s)", on, r.Label, r.Reason)
		}
	}
}
