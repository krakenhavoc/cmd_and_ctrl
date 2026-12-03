package effects

import (
	"strings"
	"unicode"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f167_helpers.go — printed-card facts and name words the Unstable
// cards of gap7 batch f167 read (S7-10, #6479).

// F167Bordered matches a card whose printing has the border `color`
// (Scryfall's spelling: "black", "white", "silver", "gold", "borderless").
// A card with no printing, as a token has none, has no border to match.
func F167Bordered(color string) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		p := c.Facts()
		return p != nil && p.BorderColor != "" && strings.EqualFold(p.BorderColor, color)
	}
}

// F167WithWatermarkOf is the mana-ability and cost reading of "a <name>
// watermark": whether the card's printing has the watermark.
func F167WithWatermarkOf(c game.Card, watermark string) bool {
	return watermark != "" && strings.EqualFold(c.PrintedWatermark(), watermark)
}

// F167ExileAPermanentYouControlWithWatermark is "Exile a permanent you
// control with a <watermark name> watermark" as a cost.
func F167ExileAPermanentYouControlWithWatermark(label, watermark string) game.AbilityCost {
	return game.AbilityCost{ExilePermanents: &game.ExilePermanentsCost{
		Count:     1,
		Watermark: watermark,
		Label:     label,
	}}
}

// F167NameWords is a name's words: runs of characters between spaces, each
// stripped of the punctuation at its ends and lower-cased. Unstable counts a
// hyphenated word as one word ("Half-Orc" is one), and a comma stays out of
// the word it follows ("Phoebe," is "phoebe").
func F167NameWords(name string) []string {
	var out []string
	for _, w := range strings.Fields(name) {
		w = strings.ToLower(strings.TrimFunc(w, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }))
		if w != "" {
			out = append(out, w)
		}
	}
	return out
}

// F167SharesAWord is "shares a complete word in its name with" another
// name: some whole word, as F167NameWords reads them, is in both.
func F167SharesAWord(a, b string) bool {
	bw := F167NameWords(b)
	for _, w := range F167NameWords(a) {
		for _, x := range bw {
			if w == x {
				return true
			}
		}
	}
	return false
}

// F167ThisCantBeBlockedThisTurn is "this creature can't be blocked this turn"
// for a triggered ability: pinned to the source as it is now (CR 611.2c), and
// nothing for a source that has left the battlefield or come back as a new
// object (CR 400.7).
func F167ThisCantBeBlockedThisTurn(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if !SourceIsStillThisPermanent(g, item) {
		return nil
	}
	return RestrictUntilEOT{Target: item.SourceCardID, Restrictions: game.CantBeBlocked, Label: "can't be blocked"}.Apply(ctx)
}
