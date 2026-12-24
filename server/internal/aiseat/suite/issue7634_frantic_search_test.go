package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestFranticSearchGoesFirstWithOtherLandsTapped pins #7634's
// Config.UntapForHand on the board of judged-ccf70abc-2151-s2: four lands
// open and nine tapped, Frantic Search and Struggle for Project Purity in
// hand. The frozen view predates Frantic Search's refunds_lands (#6767),
// so the position itself stays a known miss and this declares it on a
// copy, as a live view does. PlanLandRefunds alone does not find the
// line: it took the worst three of twelve tapped lands to come back, none
// of them sure to make {U}.
func TestFranticSearchGoesFirstWithOtherLandsTapped(t *testing.T) {
	const id = "judged-ccf70abc-2151-s2"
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
			if hand[j].Name == "Frantic Search" {
				if hand[j].Purpose.RefundsLands != 0 {
					t.Fatal("the frozen view declares refunds_lands; the position should pass by itself")
				}
				hand[j].Purpose.RefundsLands = 3
				declared = true
			}
		}
	}
	if !declared {
		t.Fatal("no Frantic Search in hand")
	}
	for _, on := range []bool{true, false} {
		cfg := heuristic.DefaultConfig()
		cfg.UntapForHand = on
		for _, r := range Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if agree := r.Outcome == OutcomeAgree; agree != on {
				t.Errorf("UntapForHand %v chose %q", on, r.Label)
			}
		}
	}
}
