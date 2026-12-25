package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestBrainstormFeedsYuriko7953WithHerRevealDeclared is judged23's
// Brainstorm under Yuriko, the Tiger's Shadow (judged-f3649a03-549-s1).
// Its frozen view predates Yuriko's RevealsTopDrains, so as captured it
// stays a known miss. With what the server sends for her trigger now
// (TestYurikoDeclaresHerRevealDrain pins the catalog's side), the bot puts
// Orochi Soul-Reaver back for her reveal to drain 6 from each opponent.
func TestBrainstormFeedsYuriko7953WithHerRevealDeclared(t *testing.T) {
	const id = "judged-f3649a03-549-s1"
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
	for i := range pos.Input.View.Battlefield.Cards {
		c := &pos.Input.View.Battlefield.Cards[i]
		if c.Name != "Yuriko, the Tiger's Shadow" {
			continue
		}
		for j := range c.AbilityRows {
			row := &c.AbilityRows[j]
			if row.Kind == "triggered" && row.Purpose == nil {
				row.Purpose = &protocol.PurposeView{RevealsTopDrains: true}
				stamped++
			}
		}
	}
	if stamped != 1 {
		t.Fatalf("stamped %d rows, want 1", stamped)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.TopCardsFeedRevealDrain = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Error("with TopCardsFeedRevealDrain off it still agrees; the switch is not what fixes it")
		}
	}
}
