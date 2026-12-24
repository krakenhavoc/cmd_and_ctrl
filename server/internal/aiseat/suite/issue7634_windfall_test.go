package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestWindfallGoesAfterTheRestOfTheHand pins #7634's
// Config.PlanHandDiscardsLast on the board of judged-f9fb3936-1329-s3:
// eight mana, with Windfall, two mana rocks and Lightning Greaves in hand.
// The frozen view predates discards_hand, so the position itself stays a
// known miss and this declares it on a copy, as a live view does.
func TestWindfallGoesAfterTheRestOfTheHand(t *testing.T) {
	const id = "judged-f9fb3936-1329-s3"
	var pos Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			own, err := LoadFile(p.path)
			if err != nil {
				t.Fatal(err)
			}
			pos = own
		}
	}
	if pos.ID == "" {
		t.Fatalf("no position named %s in %s", id, strengthDir)
	}
	declared := false
	for i := range pos.Input.View.Seats {
		hand := pos.Input.View.Seats[i].Hand.Cards
		for j := range hand {
			if hand[j].Name == "Windfall" {
				if hand[j].Purpose != nil {
					t.Fatal("the frozen view declares a purpose; the position should pass by itself")
				}
				hand[j].Purpose = &protocol.PurposeView{DiscardsHand: true}
				declared = true
			}
		}
	}
	if !declared {
		t.Fatal("no Windfall in hand")
	}
	for _, on := range []bool{true, false} {
		cfg := heuristic.DefaultConfig()
		cfg.PlanHandDiscardsLast = on
		for _, r := range Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if agree := r.Outcome == OutcomeAgree; agree != on {
				t.Errorf("PlanHandDiscardsLast %v chose %q (%s)", on, r.Label, r.Reason)
			}
		}
	}
}
