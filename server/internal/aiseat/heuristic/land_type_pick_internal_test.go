package heuristic

import (
	"context"
	"testing"
)

// TestMarchNamesTheTypeOurLandsHave pins #3615 data49's two March from
// Velis Vel resolutions (#7442), seed 7490507 seating B. Turn 10: Urza's
// Mine and a Forest with an everything counter, so Urza's or Mine makes
// two copies. Turn 11: Urza's Tower too, so Urza's makes three. With the
// switch off every type scores 0 and Cave, the first, wins.
func TestMarchNamesTheTypeOurLandsHave(t *testing.T) {
	const pre = "March from Velis Vel — choose a nonbasic land type: "
	for _, tc := range []struct {
		id   string
		want []string
	}{
		{"land-type-pick-c014d3bb-1555-s0", []string{pre + "Mine", pre + "Urza's"}},
		{"land-type-pick-c014d3bb-1622-s0", []string{pre + "Urza's"}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			in := loadStrengthPosition(t, tc.id)
			chose := func(cfg Config) string {
				t.Helper()
				d, err := NewWithConfig(cfg).Decide(context.Background(), in)
				if err != nil {
					t.Fatal(err)
				}
				return in.Moves[d.Index].Label
			}
			got := chose(DefaultConfig())
			ok := false
			for _, w := range tc.want {
				ok = ok || got == w
			}
			if !ok {
				t.Errorf("chose %q, want one of %q", got, tc.want)
			}
			off := DefaultConfig()
			off.LandTypePickCountsOwn = false
			if got := chose(off); got != pre+"Cave" {
				t.Errorf("switch off: chose %q, want the first answer, Cave", got)
			}
		})
	}
}
