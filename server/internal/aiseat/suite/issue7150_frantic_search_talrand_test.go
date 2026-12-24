package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestFranticSearchForTalrandsDrakes7150 is judged-f4392d75-2282-s3 with
// what the server sends for its cards now. The frozen view predates
// Frantic Search's refunds_lands and Talrand's you_cast row (#6696), so the
// position itself stays a known miss.
func TestFranticSearchForTalrandsDrakes7150(t *testing.T) {
	const id = "judged-f4392d75-2282-s3"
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
	if pos.ID == "" {
		t.Fatalf("no position named %s in %s", id, strengthDir)
	}
	search, talrand := 0, 0
	for i := range pos.Input.View.Seats {
		hand := pos.Input.View.Seats[i].Hand.Cards
		for j := range hand {
			if c := &hand[j]; c.Name == "Frantic Search" && c.Purpose != nil {
				if c.Purpose.RefundsLands != 0 {
					t.Fatal("the frozen view declares refunds_lands; drop the stamp")
				}
				c.Purpose.RefundsLands = 3
				search++
			}
		}
	}
	bf := pos.Input.View.Battlefield.Cards
	for i := range bf {
		if c := &bf[i]; c.Name == "Talrand, Sky Summoner" && len(c.AbilityRows) == 1 {
			if c.AbilityRows[0].Purpose != nil {
				t.Fatal("the frozen view declares Talrand's row; the position should pass by itself")
			}
			c.AbilityRows[0].Purpose = &protocol.PurposeView{Fires: "you_cast", CastSpells: "instant_or_sorcery",
				Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 2, CreatureTokenToughness: 2, CreatureTokenKeywords: "flying"}
			talrand++
		}
	}
	if search != 1 || talrand != 1 {
		t.Fatalf("stamped %d Frantic Search and %d Talrand, want one of each", search, talrand)
	}
	for _, on := range []bool{true, false} {
		cfg := heuristic.DefaultConfig()
		cfg.RefundedDrawNow = on
		for _, r := range Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if agree := r.Outcome == OutcomeAgree; agree != on {
				t.Errorf("RefundedDrawNow %v chose %q (%s)", on, r.Label, r.Reason)
			}
		}
	}
}
