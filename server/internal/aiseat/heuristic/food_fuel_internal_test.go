package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestFoodFuelIsKept is #8193's judged-44203ade-1183-s2: two Foods beside
// Insatiable Frugivore's "{3}{B}, Sacrifice X Foods" pump at 34 life.
func TestFoodFuelIsKept(t *testing.T) {
	const id = "judged-44203ade-1183-s2"
	ate := func(label string) bool { return strings.HasPrefix(label, "Food: ") }

	if got := decideLabel(t, DefaultConfig(), loadStrengthInput(t, id)); got != "Pass priority" {
		t.Errorf("chose %q, want Pass priority", got)
	}
	off := DefaultConfig()
	off.FoodKeptAsFuel = false
	if got := decideLabel(t, off, loadStrengthInput(t, id)); !ate(got) {
		t.Errorf("switch off: chose %q, want the Food eaten, as before", got)
	}

	// A sacrifice cost that doesn't name Foods fuels nothing here.
	in := loadStrengthInput(t, id)
	for i := range in.View.Battlefield.Cards {
		for j := range in.View.Battlefield.Cards[i].ActivatedAbilities {
			a := &in.View.Battlefield.Cards[i].ActivatedAbilities[j]
			if a.SacrificeOptions != nil {
				a.SacrificeLabel = "X artifacts"
			}
		}
	}
	if got := decideLabel(t, DefaultConfig(), in); !ate(got) {
		t.Errorf("with no Food cost: chose %q, want the Food eaten, as before", got)
	}

	// In the danger zone the life comes first.
	in = loadStrengthInput(t, id)
	in.View.Seats = append([]protocol.PlayerView(nil), in.View.Seats...)
	in.View.Seats[2].Life = 5
	if got := decideLabel(t, DefaultConfig(), in); !ate(got) {
		t.Errorf("at 5 life: chose %q, want the Food eaten", got)
	}
}
