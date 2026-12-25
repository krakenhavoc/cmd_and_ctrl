package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestKazaPosition7896WithTheRowStamped is judged60's Kaza window
// (#7896), replayed on develop bb5e82b69 as judged-72fab4cc-495-s2. Its
// frozen view predates the reduction Kaza, Roil Chaser's tap row declares,
// so as captured it stays a known miss. With the row as the server sends
// it now, the bot taps Kaza for Embrace the Unknown, and with
// PriceNextSpellReductions off it equips the Boots again.
func TestKazaPosition7896WithTheRowStamped(t *testing.T) {
	const id = "judged-72fab4cc-495-s2"
	pos := issue7652Position(t, id)
	stamped := 0
	cards := pos.Input.View.Battlefield.Cards
	for i := range cards {
		for j := range cards[i].ActivatedAbilities {
			if a := &cards[i].ActivatedAbilities[j]; cards[i].Name == "Kaza, Roil Chaser" && a.Purpose != nil {
				a.Purpose.NextSpellReducesPer, a.Purpose.NextSpellReducesInstantSorcery = "Wizard", true
				stamped++
			}
		}
	}
	if stamped != 1 {
		t.Fatalf("%s: stamped %d rows, want 1", id, stamped)
	}
	if ok, chose := agrees7652(pos, heuristic.DefaultConfig()); !ok {
		t.Errorf("%s: today's heuristic chose %s", id, chose)
	}
	off := heuristic.DefaultConfig()
	off.PriceNextSpellReductions = false
	if ok, _ := agrees7652(pos, off); ok {
		t.Errorf("%s: with PriceNextSpellReductions off it still agrees; the switch is not what fixes it", id)
	}
}
