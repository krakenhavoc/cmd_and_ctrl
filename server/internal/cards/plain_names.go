package cards

import (
	"strings"
	"unicode"
)

// typographic folds the punctuation and spaces that phones, documents and
// chat apps put in place of the plain ones a card's name is printed with.
var typographic = strings.NewReplacer(
	"\u2018", "'", "\u2019", "'", "\u02bc", "'", "\u00b4", "'", "`", "'",
	"\u201c", "\"", "\u201d", "\"",
	"\u2010", "-", "\u2011", "-", "\u2013", "-", "\u2212", "-",
	"\u00a0", " ", "\u2007", " ", "\u2009", " ", "\u202f", " ",
)

// plainLetters are the accented Latin letters, lower-case, and what a
// player without them on the keyboard types.
var plainLetters = map[rune]string{
	'à': "a", 'á': "a", 'â': "a", 'ã': "a", 'ä': "a", 'å': "a", 'ā': "a", 'æ': "ae",
	'ç': "c", 'ć': "c", 'č': "c",
	'è': "e", 'é': "e", 'ê': "e", 'ë': "e", 'ē': "e",
	'ì': "i", 'í': "i", 'î': "i", 'ï': "i", 'ī': "i",
	'ñ': "n", 'ń': "n",
	'ò': "o", 'ó': "o", 'ô': "o", 'õ': "o", 'ö': "o", 'ø': "o", 'ō': "o", 'œ': "oe",
	'š': "s", 'ś': "s",
	'ù': "u", 'ú': "u", 'û': "u", 'ü': "u", 'ū': "u",
	'ý': "y", 'ÿ': "y", 'ž': "z",
}

// foldAccents returns a normalised name with its accents removed. It also
// drops combining accents, which is how macOS copies one.
func foldAccents(key string) string {
	if strings.IndexFunc(key, func(r rune) bool { return r > unicode.MaxASCII }) < 0 {
		return key
	}
	var b strings.Builder
	for _, r := range key {
		r = unicode.ToLower(r)
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if plain, ok := plainLetters[r]; ok {
			b.WriteString(plain)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// plainNames maps each accented key of the maps, its accents folded away,
// to the key.
func plainNames(named ...map[string]Card) map[string]string {
	out := map[string]string{}
	for _, m := range named {
		for key := range m {
			plain := foldAccents(key)
			if plain == key {
				continue
			}
			// Two names that fold alike: the same one every load.
			if have, ok := out[plain]; !ok || key < have {
				out[plain] = key
			}
		}
	}
	return out
}
