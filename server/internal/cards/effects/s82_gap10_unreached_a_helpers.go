package effects

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap10_unreached_a_helpers.go — helpers for the S82 GAP10 cards that no
// earlier batch reached (#6479): the S8-35 word prompts read against a whole
// object, not just its Oracle text.

// RulesTextOrTypeLineHasWord reports whether `word` is in c's rules text or
// type line (Third Stage of Magic Design), matched as game.TextHasWord does:
// case-insensitively and as a whole word. The rules text is the card's
// Oracle text (game.RulesTextOf); a token, which has no Oracle text, reads
// the text its template prints (game.TokenTextOf) and the keywords its row
// prints. The type line is read through the layered view (game.EffectiveOf)
// for a permanent, and as printed for a card in another zone.
func RulesTextOrTypeLineHasWord(c *game.Card, word string) bool {
	if c == nil || c.FaceDown || strings.TrimSpace(word) == "" {
		return false
	}
	text := game.RulesTextOf(c)
	if game.IsTokenPtr(c) {
		text += "\n" + game.TokenTextOf(c) + "\n" + strings.Join(c.Keywords, ", ")
	}
	if game.TextHasWord(text, word) {
		return true
	}
	// The type line as it reads: a changeling's says "Shapeshifter", not
	// every creature type it is.
	eff := game.EffectiveOf(c)
	parts := append(append(append([]string{}, eff.Supertypes...), eff.Types...), eff.Subtypes...)
	return game.TextHasWord(strings.Join(parts, " "), word)
}
