package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// #8170: a permanent whose attack tax charges each creature attacking its
// controller a flat generic amount declares it on the card, for the bot.
func TestAttackTaxOnYouDeclarations(t *testing.T) {
	for _, c := range []struct {
		oracle, name string
		tax          int
	}{
		{"e828b189-0e8f-43b8-b909-4c23e742e028", "Ghostly Prison", 2},
		{"ea9709b6-4c37-4d5a-b04d-cd4c42e4f9dd", "Propaganda", 2},
		{"75e09ac6-d789-4c4d-9aca-845d68f3899f", "Windborn Muse", 2},
		{"69aa6809-5468-413a-94c9-562e6de93957", "Baird, Steward of Argive", 1},
		{"0e3ac581-3d78-4879-9afb-3db69c5c47a5", "Archon of Absolution", 1},
	} {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", c.name)
			continue
		}
		if spec.Name != c.name {
			t.Errorf("%s: oracle id names %q", c.name, spec.Name)
		}
		if got := spec.Purpose.AttackTaxOnYou; got != c.tax {
			t.Errorf("%s declares AttackTaxOnYou %d, want %d", c.name, got, c.tax)
		}
		if len(spec.AttackTaxes) != 1 {
			t.Errorf("%s has %d attack taxes, want the one it declares", c.name, len(spec.AttackTaxes))
		}
	}
}
