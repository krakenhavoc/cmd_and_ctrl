package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestKaitoWaitsForCombat7620WithHisRowsDeclared is judged26's Kaito, Bane
// of Nightmares window. Its frozen view predates the purposes his 0 and his
// −2 declare, so as captured it stays a known miss. With what the server
// sends for those rows now (TestKaitoBaneDeclaresHisDrawAndHisStun pins the
// catalog's side), the bot attacks before it uses him.
func TestKaitoWaitsForCombat7620WithHisRowsDeclared(t *testing.T) {
	const id = "judged-f169e2ec-642-s2"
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
	declared := map[string]*protocol.PurposeView{
		"0: Surveil 2. Then draw a card for each opponent who lost life this turn.": {DrawsCounted: "opponents_lost_life"},
		"−2: Tap target creature. Put two stun counters on it.":                     {StunsTarget: 2},
	}
	stamped := 0
	for i := range pos.Input.View.Battlefield.Cards {
		c := &pos.Input.View.Battlefield.Cards[i]
		if c.Name != "Kaito, Bane of Nightmares" {
			continue
		}
		for j := range c.ActivatedAbilities {
			row := &c.ActivatedAbilities[j]
			if pv := declared[row.Label]; pv != nil && row.Purpose == nil {
				row.Purpose = pv
				stamped++
			}
		}
	}
	if stamped != 2 {
		t.Fatalf("stamped %d rows, want 2", stamped)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceStunRows = false
	cfg.LifeLossDrawsAfterCombat = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Error("with PriceStunRows and LifeLossDrawsAfterCombat off it still agrees; the switches are not what fixes it")
		}
	}
}
