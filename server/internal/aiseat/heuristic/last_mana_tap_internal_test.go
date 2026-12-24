package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestLastTokenForAManaAbilityIsKept is #7671's judged-66ef9675-857-s3: the
// bot's only Food is the only token Hazel of the Rootbloom can tap for mana.
func TestLastTokenForAManaAbilityIsKept(t *testing.T) {
	const id = "judged-66ef9675-857-s3"
	ate := func(label string) bool { return strings.HasPrefix(label, "Food: ") }

	if got := decideLabel(t, DefaultConfig(), loadStrengthInput(t, id)); got != "Pass priority" {
		t.Errorf("chose %q, want Pass priority", got)
	}
	off := DefaultConfig()
	off.LastManaTapKept = false
	if got := decideLabel(t, off, loadStrengthInput(t, id)); !ate(got) {
		t.Errorf("switch off: chose %q, want the Food eaten, as before", got)
	}

	// A second token for Hazel to tap: this Food is not the last.
	in := loadStrengthInput(t, id)
	cards := in.View.Battlefield.Cards
	for i := range cards {
		for j := range cards[i].ManaAbilities {
			if o := cards[i].ManaAbilities[j].TapOthersOptions; o != nil {
				o.Cards = append(o.Cards, "another-token")
			}
		}
	}
	if got := decideLabel(t, DefaultConfig(), in); !ate(got) {
		t.Errorf("with a second token to tap: chose %q, want the Food priced as before", got)
	}

	// In the danger zone the life comes first.
	in = loadStrengthInput(t, id)
	in.View.Seats = append([]protocol.PlayerView(nil), in.View.Seats...)
	in.View.Seats[3].Life = 5
	if got := decideLabel(t, DefaultConfig(), in); !ate(got) {
		t.Errorf("at 5 life: chose %q, want the Food eaten", got)
	}
}
