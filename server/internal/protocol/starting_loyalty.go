package protocol

import (
	"unicode"
	"unicode/utf8"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// viewStartingLoyalty is CardView.StartingLoyalty: the loyalty a
// planeswalker card enters the battlefield with (CR 306.5b, #6595), zero
// for any other card. typeLine is the card's effective type line, the
// one CardView.TypeLine carries (effectiveTypeLine).
func viewStartingLoyalty(c *game.Card, typeLine string) int {
	if !mentionsPlaneswalker(typeLine) {
		return 0
	}
	return max(game.StartingLoyaltyForEffect(*c), 0)
}

// mentionsPlaneswalker is strings.Contains(strings.ToLower(s),
// "planeswalker") without the lowered copy (#7065, perf4: the copy was a
// third of the cost of projecting a library card). strings.ToLower maps
// each rune through unicode.ToLower, one rune out for one rune in (an
// invalid byte becomes U+FFFD), so the word is in the lowered string
// exactly when twelve consecutive runes of s lower to its letters, which
// is what this asks: the Kelvin sign still lowers to a k.
func mentionsPlaneswalker(s string) bool {
	const word = "planeswalker"
	for i := 0; i < len(s); {
		if lowersTo(s[i:], word) {
			return true
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		i += size
	}
	return false
}

// lowersTo reports whether s begins with runes that unicode.ToLower maps
// to the ASCII word, one rune per letter.
func lowersTo(s, word string) bool {
	p := 0
	for k := 0; k < len(word); k++ {
		if p >= len(s) {
			return false
		}
		r, size := rune(s[p]), 1
		if r >= utf8.RuneSelf {
			r, size = utf8.DecodeRuneInString(s[p:])
		}
		if unicode.ToLower(r) != rune(word[k]) {
			return false
		}
		p += size
	}
	return true
}
