package heuristic

import (
	"context"
	"testing"
)

// TestRaceLeftoverKillsAnUndefendedWalker is #8017's
// judged-ffddfdd9-1496-s2 (judged67): a race at heuristic3 has its four
// attackers declared, and Marauding Raptor is left beside Ugin, the
// Ineffable on 1 loyalty, whose controller has no creature. On 37 life
// the reserve is spare, so Raptor kills Ugin. Off, or with no spare
// reserve to read (Config.RaceSpendsSpareReserve off), it stays home.
func TestRaceLeftoverKillsAnUndefendedWalker(t *testing.T) {
	in := loadStrengthInput(t, "judged-ffddfdd9-1496-s2")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := pick(DefaultConfig()); got != "Attack Ugin, the Ineffable with Marauding Raptor" {
		t.Errorf("chose %q, want Marauding Raptor at Ugin", got)
	}
	off := DefaultConfig()
	off.RaceSpareKillsWalker = false
	if got := pick(off); got != "Pass priority" {
		t.Errorf("switch off: chose %q, want the race's pass, as before", got)
	}
	noSpare := DefaultConfig()
	noSpare.RaceSpendsSpareReserve = false
	if got := pick(noSpare); got != "Pass priority" {
		t.Errorf("no spare reserve read: chose %q, want the race's pass", got)
	}
}
