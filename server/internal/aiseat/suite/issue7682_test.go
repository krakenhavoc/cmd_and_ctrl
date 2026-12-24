package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestOversimplify7682WithItsReturnsStamped is judged-bbfde25a-920-s3. Its
// frozen view predates a sweep's `returns`, so as captured it stays a known
// miss. With what the server sends for Oversimplify now, the bot plays
// Island for Kodama of the East Tree, not the sweep that gives each opponent
// a Fractal as big as the creatures it took.
func TestOversimplify7682WithItsReturnsStamped(t *testing.T) {
	const id = "judged-bbfde25a-920-s3"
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
	for i := range pos.Input.View.Seats {
		hand := pos.Input.View.Seats[i].Hand.Cards
		for j := range hand {
			if hand[j].Name == "Oversimplify" && hand[j].Purpose != nil && hand[j].Purpose.Sweep != nil {
				hand[j].Purpose.Sweep.Returns = &protocol.SweepReturnView{CreatureTokens: 1, PerPlayer: true, TotalPowerCounters: true}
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
	cfg.PriceSweepReturns = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Error("with PriceSweepReturns off it still agrees; the switch is not what fixes it")
		}
	}
}
