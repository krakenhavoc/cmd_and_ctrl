package heuristic

import (
	"strings"
	"testing"
)

// TestYurikoHitsAPlayerOverAPlaneswalker pins #7351's
// judged-02a5dffd-1664-s1: with no opposing blocker, Yuriko, the Tiger's
// Shadow attacks a player, whose damage fires her reveal and drain,
// rather than taking 1 of Nissa, Who Shakes the World's 8 loyalty.
func TestYurikoHitsAPlayerOverAPlaneswalker(t *testing.T) {
	in := loadStrengthPosition(t, "judged-02a5dffd-1664-s1")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(t.Context(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label + " — " + d.Reason
	}
	on := pick(DefaultConfig())
	if !strings.HasPrefix(on, "Attack heuristic0 with Yuriko") && !strings.HasPrefix(on, "Attack heuristic2 with Yuriko") {
		t.Errorf("switch on: %s; want Yuriko at a player", on)
	}
	off := DefaultConfig()
	off.AttackPricesHitTriggers = false
	if got := pick(off); !strings.HasPrefix(got, "Attack Nissa, Who Shakes the World with Yuriko") {
		t.Errorf("switch off: %s; want the old attack at Nissa", got)
	}
}
