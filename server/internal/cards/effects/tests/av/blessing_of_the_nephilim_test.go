package testsav

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

const blessingOfTheNephilimOracle = "0904cc0e-e2c9-4a85-89c7-4254fd423bf8"

func TestBlessingOfTheNephilimGivesPlusOnePlusOnePerColor(t *testing.T) {
	for _, tc := range []struct {
		name   string
		colors []string
		bonus  int
	}{
		{"colorless", nil, 0},
		{"mono", []string{"G"}, 1},
		{"two colors", []string{"G", "W"}, 2},
		{"three colors", []string{"G", "W", "U"}, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			host := effectstest.B31Push(g, me.ID, "Host", "Creature — Test", "", "", 2, 2, tc.colors...)
			effectstest.AuraCast(t, g, "Blessing of the Nephilim", blessingOfTheNephilimOracle, host)
			if got := effectstest.EffectivePower(t, g, host); got != 2+tc.bonus {
				t.Errorf("power %d, want %d", got, 2+tc.bonus)
			}
			if got := effectstest.EffectiveToughness(t, g, host); got != 2+tc.bonus {
				t.Errorf("toughness %d, want %d", got, 2+tc.bonus)
			}
		})
	}
}
