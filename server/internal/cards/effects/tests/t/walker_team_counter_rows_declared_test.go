package testst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// #9918 (bot286): a planeswalker row that puts a +1/+1 counter on each
// creature its controller controls declares TeamCounters, so the
// heuristic prices it by the board (team_counters.go, #6665). Elspeth,
// Storm Slayer's 0 declared nothing and was priced at the flat 0.50
// whatever the board. The ultimates with team counters (Domri, City
// Smasher; Ajani Unyielding) are #7912's.
func TestWalkerTeamCounterRowsDeclareThem(t *testing.T) {
	for _, tc := range []struct {
		name, oracle, label, subtype string
	}{
		{"Elspeth, Storm Slayer", "f78af825-023a-42e9-8374-5c52303a1417", "0: Put a +1/+1 counter on each creature you control.", ""},
		{"Nissa, Voice of Zendikar", "b0f36bf7-bdde-4576-9eca-ec02d41326ab", "−2: Put a +1/+1 counter on each creature you control.", ""},
		{"Ajani Goldmane", "dfb5f660-fd8b-4b7b-934c-6a71cd182f15", "−1: Put a +1/+1 counter on each creature you control.", ""},
		{"Ajani, the Greathearted", "f5d9be71-91d0-4166-ba58-cbbf5d490c40", "−2: Put a +1/+1 counter on each creature you control", ""},
		{"Ajani, Nacatl Pariah", "2588f348-d7a3-46c8-9ace-dca53ed5ef99#1", "+2: Put a +1/+1 counter on each Cat you control.", "Cat"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec, ok := effects.Lookup(tc.oracle)
			if !ok {
				t.Fatalf("%s is not registered", tc.name)
			}
			found := false
			for _, a := range spec.Activated {
				if len(a.Label) < len(tc.label) || a.Label[:len(tc.label)] != tc.label {
					continue
				}
				found = true
				if a.Purpose.TeamCounters != 1 || a.Purpose.TeamSubtype != tc.subtype {
					t.Errorf("%q declares TeamCounters %d, TeamSubtype %q; want 1, %q", a.Label, a.Purpose.TeamCounters, a.Purpose.TeamSubtype, tc.subtype)
				}
			}
			if !found {
				t.Fatalf("%s has no row starting %q", tc.name, tc.label)
			}
		})
	}
}
