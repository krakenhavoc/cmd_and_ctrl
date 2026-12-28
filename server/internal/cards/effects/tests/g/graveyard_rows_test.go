package testsg

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9054: a triggered or activated row that works while its card is in a
// graveyard is marked InGraveyard, so the bot can keep the card when a
// cost would exile it; a row on the card's own arrival there is not.
func TestGraveyardRowsAreMarked(t *testing.T) {
	cases := []struct {
		name, oracle string
		kind         game.AbilityRowKind
		want         bool
	}{
		{"Bridge from Below", "0f071f64-b69b-4fa0-999c-5028429e3cfb", game.AbilityRowTriggered, true},
		{"Bloodghast", "e97f9c2b-b41e-4f36-9245-77c0ac125647", game.AbilityRowTriggered, true},
		{"Fleshless Gladiator", "8e33d6e5-30a2-48b4-826c-09aa75bbba27", game.AbilityRowActivated, true},
		{"Narcomoeba", "dc65bb62-4ba2-4ec1-b3b9-9c51e64cbfc8", game.AbilityRowTriggered, false},
		{"Kozilek, Butcher of Truth", "7b8528b0-71eb-4c9e-bed9-aa2d2e84038f", game.AbilityRowTriggered, false},
	}
	for _, c := range cases {
		seen, any := false, false
		for _, r := range game.AbilityRowsOf(game.Card{OracleID: c.oracle}) {
			if r.Kind != c.kind {
				continue
			}
			seen = true
			any = any || r.InGraveyard
		}
		if !seen {
			t.Errorf("%s: no %s row", c.name, c.kind)
			continue
		}
		if any != c.want {
			t.Errorf("%s: a %s row InGraveyard = %v, want %v", c.name, c.kind, any, c.want)
		}
	}
	// Bridge from Below's two rows are both graveyard rows.
	for _, r := range game.AbilityRowsOf(game.Card{OracleID: "0f071f64-b69b-4fa0-999c-5028429e3cfb"}) {
		if r.Kind == game.AbilityRowTriggered && !r.InGraveyard {
			t.Errorf("Bridge from Below: row %q not InGraveyard", r.Label)
		}
	}
}
