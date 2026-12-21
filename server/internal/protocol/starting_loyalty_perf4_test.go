package protocol

import (
	"strings"
	"testing"
)

// TestMentionsPlaneswalkerIsTheLoweredContains holds the allocation-free
// test to the one it replaced (#7065, perf4), on printed type lines and
// on the runes where lowering is not ASCII's.
func TestMentionsPlaneswalkerIsTheLoweredContains(t *testing.T) {
	cases := []string{
		"", "Planeswalker", "planeswalker", "PLANESWALKER", "Legendary Planeswalker — Jace",
		"Creature — Human Wizard", "Legendary Creature — Planeswalker Hunter", "Planeswalke",
		"Tribal Instant — Elf", "Legendary Enchantment Creature — God", "PlanesWalker—x",
		"Plane", "Planes\u00adwalker", "Planeswal\u212Aer", "PLANESWAL\u212AER — X", "Planeswalker\xff",
		"\xffplaneswalker", "plane\xffswalker", "Planeswalke\u0280", "\u0130 Planeswalker", "x—planeswalker—y",
		"pplaneswalker", "planeswalkeR", "\uFF30laneswalker",
	}
	for _, s := range cases {
		want := strings.Contains(strings.ToLower(s), "planeswalker")
		if got := mentionsPlaneswalker(s); got != want {
			t.Errorf("mentionsPlaneswalker(%q) = %v, the lowered Contains says %v", s, got, want)
		}
	}
}

func FuzzMentionsPlaneswalker(f *testing.F) {
	for _, s := range []string{"Legendary Planeswalker — Jace", "Planeswal\u212Aer", "a\xffb"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if got, want := mentionsPlaneswalker(s), strings.Contains(strings.ToLower(s), "planeswalker"); got != want {
			t.Fatalf("mentionsPlaneswalker(%q) = %v, want %v", s, got, want)
		}
	})
}
