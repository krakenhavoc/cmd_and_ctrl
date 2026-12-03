package effects

import (
	"strings"
	"unicode"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f159_helpers.go — vocabulary over a card's NAME for the Unfinity
// and Unhinged cards of S82 batch f159 (#6479): letters, vowels and words.

// Alphabet is the twenty-six letters of the English alphabet, upper case.
const Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

// LetterOptions is the prompt rows of "choose a letter": one row per letter,
// A first (the always-legal option a bot with no opinion takes). A letter in
// `except` is left out ("choose two letters" asks the second without the
// first).
func LetterOptions(except ...string) []game.ChoiceOption {
	var out []game.ChoiceOption
	for _, r := range Alphabet {
		l := string(r)
		skip := false
		for _, e := range except {
			if strings.EqualFold(e, l) {
				skip = true
			}
		}
		if !skip {
			out = append(out, game.ChoiceOption{Label: l})
		}
	}
	return out
}

// NameBeginsWithLetter reports whether the first letter of name is letter,
// without regard to case, the reading CR 123.6d gives a name sticker
// ("begins with"): a leading character that is not a letter is skipped.
func NameBeginsWithLetter(name, letter string) bool {
	r := []rune(letter)
	return len(r) == 1 && game.StickerBeginsWith(name, r[0])
}

// NameHasLetter reports whether name has letter in it, without regard to
// case.
func NameHasLetter(name, letter string) bool {
	return letter != "" && strings.Contains(strings.ToLower(name), strings.ToLower(letter))
}

// NameWordCount is the number of words in a name: runs of characters
// between spaces ("Fire // Ice" is three; "Monkey Monkey Monkey" is three).
func NameWordCount(name string) int { return len(strings.Fields(name)) }

// UniqueVowelsInName is the number of different vowels (A, E, I, O, U and Y)
// in name, the count Disemvowel uses.
func UniqueVowelsInName(name string) int { return game.StickerUniqueVowels(name) }

// NameComesAfter reports whether a's name comes strictly after b's
// alphabetically (Jetpack Janitor's alpha strike): compared letter by
// letter without regard to case.
func NameComesAfter(a, b string) bool {
	return strings.Compare(foldName(a), foldName(b)) > 0
}

func foldName(s string) string {
	return strings.Map(func(r rune) rune { return unicode.ToLower(r) }, s)
}
