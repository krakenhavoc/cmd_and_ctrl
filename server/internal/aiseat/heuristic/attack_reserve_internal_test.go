package heuristic

import (
	"context"
	"strings"
	"testing"
)

// TestTheAttackReserveCountsSummoningSickBlockers pins #3615 judged28's
// judged-27c82f68-1139-s0: at 13 life, below ReserveLife, with Olivia,
// Opulent Outlaw untapped and Kamber, the Plunderer and Laurine, the
// Diversion summoning sick, and no untapped flyer at the table. Kamber
// and Laurine block the crack-back, so Olivia is not the reserve and
// attacks. With the switch off she was the only creature offered an
// attack, so she stayed home. The guard: with Kamber and Laurine tapped
// she is the only blocker again, and the reserve keeps her home.
func TestTheAttackReserveCountsSummoningSickBlockers(t *testing.T) {
	in := loadStrengthPosition(t, "judged-27c82f68-1139-s0")
	chose := func(cfg Config) string {
		t.Helper()
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := chose(DefaultConfig()); !strings.HasPrefix(got, "Attack ") {
		t.Errorf("chose %q: Kamber and Laurine hold the reserve, so Olivia attacks", got)
	}
	off := DefaultConfig()
	off.ReserveCountsBlockers = false
	if got := chose(off); got != "Pass priority" {
		t.Errorf("switch off: chose %q, want the old pass", got)
	}
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name == "Kamber, the Plunderer" || c.Name == "Laurine, the Diversion" {
			c.Tapped = true
		}
	}
	if got := chose(DefaultConfig()); got != "Pass priority" {
		t.Errorf("Kamber and Laurine tapped: chose %q, want Olivia kept home as the reserve", got)
	}
}
