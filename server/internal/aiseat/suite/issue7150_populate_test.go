package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestTrostaniPopulates7150WithHerRowDeclared is judged32's window, where
// the bot passed with Trostani, Selesnya's Voice untapped and eleven mana
// open. The frozen view predates the `populate` her row declares, so as
// captured it stays a known miss. With what the server sends for the row now
// (TestEveryPlainPopulateRowDeclaresIt pins the catalog's side), the bot
// populates.
func TestTrostaniPopulates7150WithHerRowDeclared(t *testing.T) {
	// A private copy: loadStrength's positions are shared.
	pos, err := LoadFile(loadIDs(t, "judged-4ae450d6-1318-s3")[0].path)
	if err != nil {
		t.Fatal(err)
	}
	stamped := 0
	for i := range pos.Input.View.Battlefield.Cards {
		c := &pos.Input.View.Battlefield.Cards[i]
		for j := range c.ActivatedAbilities {
			if row := &c.ActivatedAbilities[j]; row.Label == "{1}{G}{W}, {T}: Populate." && row.Purpose != nil && row.Purpose.Populate == 0 {
				row.Purpose.Populate = 1
				stamped++
			}
		}
	}
	if stamped != 1 {
		t.Fatalf("stamped %d rows, want 1", stamped)
	}
	for _, r := range Run(context.Background(), []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.PricePopulateProliferate = false
	for _, r := range Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Error("with PricePopulateProliferate off it still agrees; the declared populate is not what fixes it")
		}
	}
}
