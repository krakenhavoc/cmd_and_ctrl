package teststo

import (
	"strings"
	"testing"
)

// trigger_order_pelt_crusade_8754_test.go — #8754: Pelt Collector at no
// counters beside Cathars' Crusade, a 3/3 entering under the same player,
// asked "These triggers both change Pelt Collector". Pelt's intervening
// "if" compares the entering creature's power with Pelt's, and Crusade
// adds the same +1 to both, so the comparison is the same in either order;
// Pelt ends with two counters either way. The "if" now declares what it
// compares (game.FootprintCondSubjectOutpowersSource).
func TestPeltCollectorBesideCrusadeDoesNotAsk(t *testing.T) {
	g, _, ids := t8723Board(t, nil, "Pelt Collector", "Cathars' Crusade")
	wurm, ch := t8723Bears(t, g)
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	if got := t8709Counters(g, ids["Pelt Collector"]); got != 2 {
		t.Errorf("Pelt Collector has %d +1/+1 counters, want 2 (its own and Crusade's)", got)
	}
	if got := t8709Counters(g, wurm); got != 1 {
		t.Errorf("the Wurm has %d +1/+1 counters, want Crusade's 1", got)
	}
}

// Where the comparison can change, it still asks: Good-Fortune Unicorn's
// counter goes on the entering creature alone, and Crusade's counter on
// each creature beside a replacement that adds counters (Hardened Scales)
// is no longer read as the same on both. Neither prompt is the tie the
// issue saw on Pelt for an undescribed "if".
func TestPeltCollectorStillAsksWhereTheComparisonCanChange(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct {
		name  string
		cards []string
	}{
		{"a counter on the entering creature alone", []string{"Pelt Collector", "Good-Fortune Unicorn"}},
		{"crusade under hardened scales", []string{"Pelt Collector", "Cathars' Crusade", "Hardened Scales"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, _, _ := t8723Board(t, nil, tc.cards...)
			_, ch := t8723Bears(t, g)
			if ch == nil {
				t.Fatalf("%v: no prompt", tc.cards)
			}
			if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
				t.Errorf("asked as undescribed: %q", ch.TriggerOrderWhy)
			}
		})
	}
}
