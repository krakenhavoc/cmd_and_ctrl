package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestTreasureStartsFranticSearch7628WithItsRefundStamped is judged36's
// Frantic Search window (seed 950410). Its frozen view predates the
// purpose's refunds_lands, so as captured it stays a known miss. With what
// the server sends for the card now, the Treasure pays for the Search,
// whose three lands then pay for Rapid Hybridization and more.
func TestTreasureStartsFranticSearch7628WithItsRefundStamped(t *testing.T) {
	const id = "judged-8dd0799e-1488-s1"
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
	for _, s := range pos.Input.View.Seats {
		for i := range s.Hand.Cards {
			if c := &s.Hand.Cards[i]; c.Name == "Frantic Search" && c.Purpose != nil {
				c.Purpose.RefundsLands = 3
				stamped++
			}
		}
	}
	if stamped != 1 {
		t.Fatalf("stamped %d cards, want 1", stamped)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.PlanOneShotRefunds = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Error("with PlanOneShotRefunds off it still agrees; the switch is not what fixes it")
		}
	}
}
