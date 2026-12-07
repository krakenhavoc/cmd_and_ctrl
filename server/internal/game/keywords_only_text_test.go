package game

import "testing"

func TestKeywordsOnlyInText(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"", true},
		{"Flying, vigilance", true},
		{"Flying (This creature can't be blocked except by creatures with flying or reach.)\nFirst strike", true},
		{"Ward {2}", true},
		{"Ward—Pay 3 life.", true},
		{"Protection from red, from white", true},
		{"Hexproof from black\nTrample", true},
		{"Islandwalk", true},
		{"Nonbasic landwalk", true},
		{"Mountaincycling {2}", true},
		{"Basic landcycling {1}{G}", true},
		{"Goblin offering", true},
		{"Escape—{3}{B}, Exile five other cards from your graveyard.", true},
		{"Equip {2}", true},
		{"Enchant creature\nEnchanted creature gets +1/+1.", false},
		{"Partner with Okaun, Eye of Chaos", true},
		{"Bushido 2", true},
		{"Flying\nWhen this creature enters, draw a card.", false},
		{"Landfall — Whenever a land you control enters, you gain 1 life.", false},
		{"Flying creatures you control get +1/+1.", false},
		{"{T}: Add {G}.", false},
		{"Flashback {2}{R}\nThis deals 2 damage to any target.", false},
	} {
		if got := KeywordsOnlyInText(tc.text); got != tc.want {
			t.Errorf("KeywordsOnlyInText(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}
