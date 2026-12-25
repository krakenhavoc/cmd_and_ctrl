package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestSpiritSistersCall7951WithItsPayoffDeclared is judged37's
// Spirit-Sister's Call window (judged-1c6863e6-1288-s2). Its frozen view
// predates data50's declaration (#7470): the trigger's row carries no
// SacrificePayoff, so every answer prices at 0 and "choose nothing" wins.
// With what the server sends for that row now
// (game.SacrificePayoff{ReturnsTarget: true}, spirit_sisters_call.go), the
// bot sacrifices the Glimmer token for Nightmare Shepherd.
func TestSpiritSistersCall7951WithItsPayoffDeclared(t *testing.T) {
	const id = "judged-1c6863e6-1288-s2"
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
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Fatalf("as captured the position already passes (%q); stamping proves nothing", r.Label)
		}
	}
	stamped := 0
	for i := range pos.Input.View.Battlefield.Cards {
		c := &pos.Input.View.Battlefield.Cards[i]
		if c.Name != "Spirit-Sister's Call" {
			continue
		}
		for j := range c.AbilityRows {
			row := &c.AbilityRows[j]
			if row.Kind == "triggered" && row.Purpose == nil {
				row.Purpose = &protocol.PurposeView{SacrificePayoff: &protocol.SacrificePayoffView{ReturnsTarget: true}}
				stamped++
			}
		}
	}
	if stamped != 1 {
		t.Fatalf("stamped %d rows, want 1", stamped)
	}
	for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.SacrificeReturnsTarget = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Error("with SacrificeReturnsTarget off it still agrees; the switch is not what fixes it")
		}
	}
}
