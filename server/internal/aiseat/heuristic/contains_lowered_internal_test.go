package heuristic

import (
	"math/rand/v2"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// contains_lowered_internal_test.go pins #9944's fast containsLowered: it
// answers exactly as strings.Contains(strings.ToLower(s), sub), for type
// lines and for any string, including runes outside ASCII that lower into
// it (the Kelvin sign, İ), invalid bytes and subs that are not lowercase
// ASCII.

func TestContainsLoweredIsContainsOfToLower(t *testing.T) {
	lines := []string{
		"", "Creature — Human Wizard", "Legendary Artifact — Equipment", "Basic Land — Forest",
		"Kindred Instant — Elf", "Artifact Creature — Construct", "Enchantment — Aura Curse",
		"Legendary Planeswalker — Teferi", "Land — Urza’s Power-Plant", "Battle — Siege",
		"\u212Aindred Sorcery", "Land \u212A", "\u0130sland", "CREATURE — ELF", "Fortification",
		"Creature \xff— Elf", "Équipement", "ÀÉÎõü — Ελληνικά", strings.Repeat("Legendary Creature — ", 10),
	}
	subs := []string{
		"", "creature", "land", "equipment", "fortification", "instant", "sorcery", "artifact",
		"legendary", "aura", "kindred", "elf", "k", "i", "isl", "kind", "Creature", "ELF",
		"— ", "é", "équipement", "ελ", "\ufffd", "e — e", " ", "power-plant", "urza’s",
	}
	check := func(s, sub string) {
		t.Helper()
		if got, want := containsLowered(s, sub), strings.Contains(strings.ToLower(s), sub); got != want {
			t.Fatalf("containsLowered(%q, %q) = %v, strings.ToLower says %v", s, sub, got, want)
		}
	}
	for _, s := range lines {
		for _, sub := range subs {
			check(s, sub)
		}
	}
	// Random strings over an alphabet that mixes cases, the em dash, the
	// runes that lower into ASCII and an invalid byte.
	alphabet := []string{"a", "B", "k", "K", "i", "I", " ", "—", "\u212A", "\u0130", "é", "É", "\xff", "-", "l", "L", "n", "D"}
	r := rand.New(rand.NewPCG(9944, 1))
	word := func(n int) string {
		var b strings.Builder
		for range n {
			b.WriteString(alphabet[r.IntN(len(alphabet))])
		}
		return b.String()
	}
	for range 20000 {
		s := word(r.IntN(24))
		check(s, strings.ToLower(word(r.IntN(4))))
		check(s, word(r.IntN(3)))
		if len(s) > 2 {
			i := r.IntN(len(s) - 1)
			check(s, strings.ToLower(s[i:i+1+r.IntN(len(s)-i-1)]))
		}
	}
}

// TestOnlyTwoRunesLowerIntoASCII pins lowersIntoASCII: of every rune
// outside ASCII, only these lower into ASCII, so a type line without them
// lowers its ASCII bytes alone into ASCII.
func TestOnlyTwoRunesLowerIntoASCII(t *testing.T) {
	var got []rune
	for r := rune(utf8.RuneSelf); r <= unicode.MaxRune; r++ {
		if unicode.ToLower(r) < utf8.RuneSelf {
			got = append(got, r)
		}
	}
	if string(got) != lowersIntoASCII {
		t.Fatalf("runes outside ASCII that lower into it: %q; lowersIntoASCII is %q", string(got), lowersIntoASCII)
	}
}
