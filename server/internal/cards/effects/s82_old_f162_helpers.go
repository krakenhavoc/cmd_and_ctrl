package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f162_helpers.go — vocabulary over permanent names for the Unhinged
// cards of S82 batch f162 (#6479).

// LetterWords is the twenty-six letters A to Z as the option words of a
// "choose a letter" as-enters prompt (ChooseOptionAsEnters), in order.
func LetterWords() []string {
	out := make([]string, 0, 26)
	for r := 'A'; r <= 'Z'; r++ {
		out = append(out, string(r))
	}
	return out
}

// DistinctEnglishLettersIn is how many of the twenty-six letters of the
// English alphabet appear in the given names taken together, case ignored.
func DistinctEnglishLettersIn(names ...string) int {
	var seen [26]bool
	n := 0
	for _, name := range names {
		for _, r := range strings.ToLower(name) {
			if r >= 'a' && r <= 'z' && !seen[r-'a'] {
				seen[r-'a'] = true
				n++
			}
		}
	}
	return n
}

// NonlandPermanentsNamedWithLetter counts the nonland permanents anyone
// controls whose name begins with letter (CR 123.6d's reading: case ignored,
// a leading character that is not a letter skipped). The base name is read
// (Card.Name), as the layer pass that asks is not finished.
func NonlandPermanentsNamedWithLetter(g *game.Game, viewer uuid.UUID, letter string) int {
	r := []rune(letter)
	if len(r) != 1 || g == nil || g.Battlefield == nil {
		return 0
	}
	n := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if !g.SeesForEffect(viewer, c) {
			continue
		}
		if !c.IsLand() && game.StickerBeginsWith(c.Name, r[0]) {
			n++
		}
	}
	return n
}
