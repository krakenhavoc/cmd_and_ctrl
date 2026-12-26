package heuristic

import (
	"strings"
	"testing"
)

// TestFightDeathReadsOutcome is #8480: Wayta's fight sent Pantlaza, the
// bot's commander, 4/4 into Thassa 5/5 (indestructible) and a 9/9
// Clavileño, priced as removing them because Tributary Instructor's draw
// made the fighter's death "pay". With Config.FightDeathReadsOutcome the
// fight is priced by its outcome plus that draw, less the recast.
func TestFightDeathReadsOutcome(t *testing.T) {
	for _, tc := range []struct{ id, victim string }{
		{"bad-fight-1a01d947-1332-s1", "Thassa, God of the Sea"},
		{"bad-fight-1a01d947-1915-s1", "Clavileño, First of the Blessed"},
	} {
		in := loadStrengthInput(t, tc.id)
		for _, on := range []bool{false, true} {
			p := New()
			p.cfg.FightDeathReadsOutcome = on
			st := p.newState(in)
			found := false
			for _, m := range in.Moves {
				if !strings.Contains(m.Label, "targeting Pantlaza, Sun-Favored and "+tc.victim) {
					continue
				}
				found = true
				v, why := p.valueOf(st, m)
				if on && v >= 0 {
					t.Errorf("%s on: Pantlaza into %s at %+.2f (%s), want below passing", tc.id, tc.victim, v, why)
				}
				if !on && v <= 0 {
					t.Errorf("%s off: Pantlaza into %s at %+.2f, want the old removal price", tc.id, tc.victim, v)
				}
			}
			if !found {
				t.Fatalf("%s: no fight of Pantlaza into %s", tc.id, tc.victim)
			}
		}
	}
}
