package effects

import (
	"slices"
	"unicode"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f164_helpers.go — vocabulary for the Unknown Event and Unhinged
// cards of S82 batch f164 (#6479), on game.PrintedFacts (S7-10).

// OriginallyPrintedIn matches a card first printed in one of the named sets
// (Scryfall codes): the earliest release of any printing of the card, not the
// printing the deck chose.
func OriginallyPrintedIn(codes ...string) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		for _, code := range codes {
			if c.PrintedOriginallyInSet(code) {
				return true
			}
		}
		return false
	}
}

// LettersInNameCount counts every letter of a name; punctuation, digits and
// spaces are not letters.
func LettersInNameCount(name string) int {
	n := 0
	for _, r := range name {
		if unicode.IsLetter(r) {
			n++
		}
	}
	return n
}

// DifferentReleaseYearsAmongOtherNontokenPermanents is Gen's count: the number
// of different years of release among the printings of the nontoken permanents
// `source`'s controller controls other than `source`. A permanent with no
// printing has no year. It walks g.Battlefield.Cards directly, so it is safe
// inside a layer pass.
func DifferentReleaseYearsAmongOtherNontokenPermanents(g *game.Game, source *game.Card) int {
	var years []int
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID == source.InstanceID || c.Controller != source.Controller || c.IsToken() {
			continue
		}
		if y := c.PrintedReleaseYear(); y != 0 && !slices.Contains(years, y) {
			years = append(years, y)
		}
	}
	return len(years)
}
