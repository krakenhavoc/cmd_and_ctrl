package effects

import (
	"strings"
	"unicode"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f166_helpers.go — vocabulary for the Unknown Event cards of S82 batch
// f166 (#6479), on game.PrintedFacts (S7-10).

// F166NameHasWord reports whether name has `word` as one of its words: a run of
// characters between spaces, with the punctuation at its ends set aside and case
// ignored ("Maro" is in "Cunning Maro, Deluxe", not in "Maroon" or "Maro-Sorcerer").
func F166NameHasWord(name, word string) bool {
	for _, w := range strings.Fields(name) {
		w = strings.TrimFunc(w, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
		if strings.EqualFold(w, word) {
			return true
		}
	}
	return false
}

// F166WordsInName counts the words of a name: runs of characters between spaces.
func F166WordsInName(name string) int { return len(strings.Fields(name)) }

// LoudSpell matches a LOUD card: mana value 5 or greater, or three or more
// words in its name.
func LoudSpell() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return c.ManaValue() >= 5 || F166WordsInName(c.Name) >= 3
	}
}

// OtherPlaytestSpell is the cost predicate for "other playtest cards you cast":
// a playtest printing that is not the modifier's own source.
func OtherPlaytestSpell() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.Card.InstanceID != q.Source.InstanceID && q.Card.PrintedPlaytest()
	}
}

// PermanentsYouControlThatAreTokensOrNamedWord counts the permanents `source`'s
// controller controls that are tokens and/or have `word` in their name. It
// walks g.Battlefield.Cards directly, so it is safe inside a layer pass.
func PermanentsYouControlThatAreTokensOrNamedWord(g *game.Game, source *game.Card, word string) int {
	return CountPermanentsYouControl(g, source, func(c *game.Card) bool {
		return c.IsToken() || F166NameHasWord(c.Name, word)
	})
}

// CreateNonlegendaryTokenCopyOfThisSpell is the body of "When you cast this
// spell, create a token that's a copy of it, except it isn't legendary"
// (Osgood, Operation Double; The Water Maro): the token is made from the spell's
// own values while it is on the stack (CR 707.2).
func CreateNonlegendaryTokenCopyOfThisSpell(g *game.Game, item *game.StackItem) error {
	return CreateTokenCopy{
		Controller: item.Controller,
		Copy:       item.SourceCardID,
		N:          1,
		Except: func(t *game.Card) {
			t.TypeLine = RemoveLegendaryFromTypeLine(t.TypeLine)
		},
	}.Apply(NewContext(g, item))
}
