package legal

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// wordAnswersCap bounds the suggestions offered for a choose_word prompt.
const wordAnswersCap = 4

// wordFallbacks are the letters-only answers offered when the board
// suggests none: words common in Oracle text, so a bot naming one for
// Meddling Kids or Tainted Monkey names something cards actually say.
var wordFallbacks = []string{"creature", "target", "player", "damage", "card", "draw", "life", "land", "spell", "counter", "flying"}

// wordAnswers lists answers the choose_word prompt `c` takes (S82 seam
// S8-35), never empty while one exists: for an artist, the artists of the
// cards in public zones and, failing those, the card database's first
// match for a common letter; for a word, common Oracle words of the
// prompt's length and, failing those, a run of one letter that is.
func (e *enumerator) wordAnswers(c *game.PendingChoice) []string {
	var out []string
	take := func(w string) bool {
		if v, ok := game.WordChoiceAccepts(c, w); ok {
			for _, have := range out {
				if strings.EqualFold(have, v) {
					return len(out) >= wordAnswersCap
				}
			}
			out = append(out, v)
		}
		return len(out) >= wordAnswersCap
	}
	if c.WordVocabulary == game.WordVocabularySet {
		// S11-04: the symbols public cards show, then the database's
		// first matches, then (a bare engine takes any label) one set.
		for _, s := range e.g.PublicSetsLocked() {
			if take(s) {
				return out
			}
		}
		if len(out) == 0 && game.Sets != nil {
			for _, s := range game.Sets.SearchSets("a", wordAnswersCap+len(c.WordExclude)) {
				if take(s) {
					return out
				}
			}
		}
		if len(out) == 0 {
			take(game.SetChoiceLabel("unh", "Unhinged"))
		}
		return out
	}
	if c.WordVocabulary == game.WordVocabularyArtist {
		for _, a := range e.g.PublicArtistsLocked() {
			if take(a) {
				return out
			}
		}
		if len(out) == 0 && game.Artists != nil {
			for _, q := range []string{"a", "e", "o"} {
				for _, a := range game.Artists.SearchArtists(q, wordAnswersCap+len(c.WordExclude)) {
					if take(a) {
						return out
					}
				}
				if len(out) > 0 {
					break
				}
			}
		}
		return out
	}
	for _, w := range wordFallbacks {
		if take(w) {
			return out
		}
	}
	if len(out) == 0 {
		n := c.WordMin
		if n < 1 {
			n = 1
		}
		take(strings.Repeat("a", n))
	}
	return out
}
