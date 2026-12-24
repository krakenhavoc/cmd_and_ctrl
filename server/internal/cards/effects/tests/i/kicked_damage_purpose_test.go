package testsi

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// TestKickedDamageCardsDeclareBothAmounts holds #7780: each "deals N
// damage, or M instead if this spell was kicked" card declares both, so
// the bot prices its pick by the damage the cast deals. Burst Lightning
// declared no amount at all, and the bot aimed it at a 12/12.
func TestKickedDamageCardsDeclareBothAmounts(t *testing.T) {
	for _, tc := range []struct {
		name, oracle   string
		damage, kicked int
	}{
		{"Burst Lightning", "ac2086fe-98ee-4280-9c7c-c5c2d6548a8b", 2, 4},
		{"Shivan Fire", "854fd120-9a51-4d37-9922-7e4b0464e0f5", 2, 4},
		{"Roil Eruption", "6798163a-864f-4844-96b1-77585a7e7ab4", 3, 5},
	} {
		spec, ok := effects.Lookup(tc.oracle)
		if !ok || spec.Name != tc.name {
			t.Fatalf("%s: not in the catalog under %s", tc.name, tc.oracle)
		}
		ts := spec.Purpose.Targets.List()
		if len(ts) != 1 || ts[0].Slot != 0 || ts[0].Damage != tc.damage || ts[0].DamageKicked != tc.kicked {
			t.Errorf("%s declares %+v, want damage %d, kicked %d at slot 0", tc.name, ts, tc.damage, tc.kicked)
		}
	}
}
