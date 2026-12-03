package effects

import (
	"strings"
	"unicode"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f160_helpers.go — vocabulary over a card's printing and its name
// for the Unfinity and Unhinged cards of S82 batch f160 (#6479).

// WithFlavorText matches a card whose printing shows flavor text (game.PrintedFacts,
// S7-10). A card with no printing (a token, a copy) shows none.
func WithFlavorText() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		p := c.Facts()
		return p != nil && strings.TrimSpace(p.FlavorText) != ""
	}
}

// NameIsAlliterative is the Unfinity definition: a name with two or more
// capitalized words that begin with the same letter ("Treacherous
// Trapezist", "Monkey Monkey Monkey"). A word is capitalized when its first
// character is an upper-case letter; the letters are compared without case.
func NameIsAlliterative(name string) bool {
	seen := map[rune]int{}
	for _, w := range strings.Fields(name) {
		first := []rune(w)[0]
		if !unicode.IsUpper(first) {
			continue
		}
		l := unicode.ToLower(first)
		seen[l]++
		if seen[l] >= 2 {
			return true
		}
	}
	return false
}

// Alliterative matches a card whose name is alliterative.
func Alliterative() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return NameIsAlliterative(c.Name) }
}

// SharesAnArtistWithAnotherPermanentYouControl reports whether the
// permanent card shares an artist (game.PrintedFacts, S7-10) with a
// permanent other than itself that `controller` controls. A card with no
// printing, or none credited, shares nothing.
func SharesAnArtistWithAnotherPermanentYouControl(g *game.Game, card game.Card, controller uuid.UUID) bool {
	artist := card.PrintedArtist()
	if artist == "" {
		return false
	}
	for _, o := range g.Battlefield.Cards {
		if o.InstanceID != card.InstanceID && o.Controller == controller && strings.EqualFold(o.PrintedArtist(), artist) {
			return true
		}
	}
	return false
}
