package suite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestFranticSearchStaysBehindAPaidSweep is the other side of #6767, on
// judged-2d9fb3ec-1804-s0: nine lands pay for the overloaded Mizzium
// Mortars already. Cast first for free, Frantic Search discards two, and
// the Mortars is among the cheapest cards in the hand to keep, so the
// plan would throw away the sweep it planned. The frozen view predates
// refunds_lands, so the test sets it.
func TestFranticSearchStaysBehindAPaidSweep(t *testing.T) {
	p, err := LoadFile(filepath.Join(strengthDir, "judged-2d9fb3ec-1804-s0.json.gz"))
	if err != nil {
		t.Fatal(err)
	}
	stamped := false
	for i := range p.Input.View.Seats {
		hand := p.Input.View.Seats[i].Hand.Cards
		for j := range hand {
			if hand[j].Name == "Frantic Search" && hand[j].Purpose != nil {
				hand[j].Purpose.RefundsLands = 3
				stamped = true
			}
		}
	}
	if !stamped {
		t.Fatal("no Frantic Search with a purpose in the view")
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range Run(context.Background(), []Position{p}, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
	}
}
