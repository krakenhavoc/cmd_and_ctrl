package legal

import "testing"

// #7540: which texts give a player protection, hexproof or shroud.
func TestPlayerProtectionClause(t *testing.T) {
	cases := []struct {
		text string
		want bool
	}{
		{"Until your next turn, your life total can't change and you gain protection from everything.", true},
		{"You gain hexproof until your next turn. You gain 3 life.", true},
		{"You and permanents you control gain hexproof until end of turn.", true},
		{"All creatures gain hexproof and indestructible until end of turn. Players gain hexproof until end of turn.", true},
		{"Target player gains shroud until end of turn.", true},
		{"You have hexproof.", true},
		{"Permanents you control gain hexproof until end of turn.", false},
		{"Permanents you control gain hexproof and indestructible until end of turn.", false},
		{"Target creature you control gains hexproof and indestructible until end of turn.", false},
		{"Creatures you control gain protection from the color of your choice until end of turn.", false},
		{"If the gift was promised, permanents you control also gain indestructible until end of turn.", false},
	}
	for _, tc := range cases {
		if got := playerProtection.MatchString(tc.text); got != tc.want {
			t.Errorf("%q: %v, want %v", tc.text, got, tc.want)
		}
	}
}
