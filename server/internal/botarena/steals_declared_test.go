package botarena

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// steals_declared_test.go is #7782: the precon decks' steals that take a
// creature for good declare Steals (#7022), which Config.StealOwnDeclined
// reads. Connive declared nothing, so the bot cast it at its own Mirko.
func TestPreconStealsDeclareSteals(t *testing.T) {
	want := map[string]string{"Connive": "mkc-revenant-recon"}
	for name, deck := range want {
		d, ok := preconDeck(deck)
		if !ok {
			t.Fatalf("no precon %s", deck)
		}
		found := false
		for _, c := range d.WithCompanion() {
			s, ok := effects.Lookup(c.OracleID)
			if !ok || s.Name != name {
				continue
			}
			found = true
			if !s.Purpose.Steals {
				t.Errorf("%s (%s) does not declare Steals", name, deck)
			}
		}
		if !found {
			t.Errorf("%s is no longer in %s; update the list", name, deck)
		}
	}
}
