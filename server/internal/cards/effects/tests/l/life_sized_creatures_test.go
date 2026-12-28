package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// Malignus and Scourge of the Skyclaves are sized by life totals, so they
// change with them while on the battlefield (CR 604.3, 613.4a).
func TestLifeSizedCreaturesFollowTheLifeTotals(t *testing.T) {
	for _, tc := range []struct {
		name, oracle  string
		before, after int // every player at 40 life, then at 15
	}{
		{"Malignus", "f90174b3-effc-4c81-8cb0-856a0646516d", 20, 8},
		{"Scourge of the Skyclaves", "c6dfc91f-bfac-40c2-99e5-0cec981f7f1f", -20, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			for _, p := range g.Seats {
				p.Life = 40
			}
			effectstest.E7Main(t, g)
			it := effectstest.B12Push(g, g.Seats[0].ID, tc.name, "Creature", tc.oracle, 0, 0)
			if p, tough := effectstest.PtOf(t, g, it); p != tc.before || tough != tc.before {
				t.Errorf("at 40 life: %d/%d, want %d/%d", p, tough, tc.before, tc.before)
			}
			g.WithWriteLock(func() {
				for _, p := range g.Seats {
					if err := g.ChangePlayerLifeForEffect(uuid.Nil, p.ID, -25); err != nil {
						t.Fatal(err)
					}
				}
			})
			if p, tough := effectstest.PtOf(t, g, it); p != tc.after || tough != tc.after {
				t.Errorf("after every player lost 25: %d/%d, want %d/%d", p, tough, tc.after, tc.after)
			}
		})
	}
}
