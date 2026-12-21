package testsr

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// rows_that_draw_a_card_test.go — #7051: an activated row whose effect
// starts "Draw a card." declares the card it draws, so the bot prices it
// as a draw (ADR 0126 §6) and not at the flat activation price: Arch of
// Orazca, Ayara, First of Locthwain and Savvy Hunter in the precons, the
// Banners, Cluestones, Skullbombs, cycling lands and loyalty draws. A
// granted row (Woodland Investigation's Clues, Mnemonic Sliver, Davriel's
// +2) is a row too. Oft-Nabbed Goat's draw is an opponent's, so it is not
// its controller's to price.
func TestActivatedDrawACardRowsDeclareDraws(t *testing.T) {
	check := func(name, where string, a effects.ActivatedAbility) {
		i := strings.Index(a.Label, ": ")
		if i < 0 || !strings.HasPrefix(a.Label[i+2:], "Draw a card.") ||
			strings.Contains(a.Label, "Only your opponents may activate") {
			return
		}
		if !declaresADraw(a.Purpose) {
			t.Errorf("%s, %s %q declares no draw", name, where, a.Label)
		}
	}
	for _, s := range effects.All() {
		for _, a := range s.Activated {
			check(s.Name, "activated row", a)
		}
		for _, g := range s.Grants {
			for _, a := range g.Activated {
				check(s.Name, "granted row", a)
			}
		}
	}
	for _, c := range []struct{ name, oracle string }{
		{"Arch of Orazca", "3bb518ff-399b-4ce7-b9ad-a1d563dd7792"},
		{"Ayara, First of Locthwain", "388168b3-ec68-4af2-b88c-6a5ec88c15f6"},
		{"Savvy Hunter", "602132c2-8ee8-41f8-bfac-cb17d32203f5"},
	} {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Fatalf("%s: not in the catalog", c.name)
		}
		found := false
		for _, a := range spec.Activated {
			if strings.Contains(a.Label, ": Draw a card.") {
				found = true
				if a.Purpose.Draws != 1 {
					t.Errorf("%s: %q declares Draws %d, want 1", c.name, a.Label, a.Purpose.Draws)
				}
			}
		}
		if !found {
			t.Errorf("%s: no draw row", c.name)
		}
	}
}

func declaresADraw(p game.Purpose) bool {
	return p.Draws > 0 || p.DrawsIsX || p.DrawsCounted != ""
}
