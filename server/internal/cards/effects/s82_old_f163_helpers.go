package effects

import (
	"slices"
	"strings"
	"unicode"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f163_helpers.go — vocabulary over a card's printing for the
// Unhinged cards of S82 batch f163 (#6479), on game.PrintedFacts (S7-10).

// PrintedRareOrMythic reports whether c's printing is rare or mythic rare. A
// card with no printing (a token, a copy) is neither.
func PrintedRareOrMythic(c game.Card) bool {
	switch strings.ToLower(c.PrintedRarity()) {
	case "rare", "mythic":
		return true
	}
	return false
}

// RareOrMythicRare matches a card whose printing is rare or mythic rare.
func RareOrMythicRare() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return PrintedRareOrMythic(c) }
}

// EachPlayerRevealsHandAndDiscardsMatching is "each player reveals their hand
// and discards all cards in it that match", players in APNAP order, each
// discard one event run through the one discard path.
func EachPlayerRevealsHandAndDiscardsMatching(ctx *Context, match func(game.Card) bool) error {
	g := ctx.Game
	for _, id := range ApnapPlayers(g) {
		p := g.PlayerByIDForEffect(id)
		if p == nil {
			continue
		}
		g.RevealHandForEffect(id)
		var ids []uuid.UUID
		for _, c := range p.Hand.Cards {
			if match(c) {
				ids = append(ids, c.InstanceID)
			}
		}
		if len(ids) == 0 {
			continue
		}
		if err := g.DiscardCardsKeyedForEffect(id, ids, ctx.Source(), game.KeyedTail{}); err != nil {
			return err
		}
	}
	return nil
}

// WordsInName counts the words of a name: runs of characters between spaces.
// A hyphenated or apostrophised name ("Urza's", "Stone-Cold") is one word.
func WordsInName(name string) int { return len(strings.Fields(name)) }

// NameWords returns the words of a name, lower-cased, with the punctuation
// at either end of each word trimmed ("Urza's Hot Tub, Deluxe" is
// "urza's", "hot", "tub", "deluxe").
func NameWords(name string) []string {
	var out []string
	for _, w := range strings.Fields(name) {
		w = strings.ToLower(strings.TrimFunc(w, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }))
		if w != "" {
			out = append(out, w)
		}
	}
	return out
}

// SharesAWordInName reports whether two names have a complete word in common.
func SharesAWordInName(a, b string) bool {
	in := map[string]bool{}
	for _, w := range NameWords(a) {
		in[w] = true
	}
	for _, w := range NameWords(b) {
		if in[w] {
			return true
		}
	}
	return false
}

// LettersInName counts the letters of a name that equal letter, without
// regard to case; punctuation and spaces are not letters.
func LettersInName(name string, letter rune) int {
	n := 0
	want := unicode.ToLower(letter)
	for _, r := range name {
		if unicode.IsLetter(r) && unicode.ToLower(r) == want {
			n++
		}
	}
	return n
}

// YouControlTwoPermanentsSharingAnArtist is Remodel's condition: you control
// two or more green permanents whose printings credit the same artist. A
// permanent with no printing (a token) credits none and shares nothing.
func YouControlTwoPermanentsSharingAnArtist(color string) func(g *game.Game, controller uuid.UUID) bool {
	return func(g *game.Game, controller uuid.UUID) bool {
		seen := map[string]int{}
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller != controller || !slices.Contains(c.EffectiveColors(), color) {
				continue
			}
			a := strings.ToLower(strings.TrimSpace(c.PrintedArtist()))
			if a == "" {
				continue
			}
			if seen[a]++; seen[a] >= 2 {
				return true
			}
		}
		return false
	}
}

// PrintedExpansionSymbols returns the different expansion symbols among the
// permanents `controller` controls, one per set, by set code. A permanent with
// no printing (a token, a copy) shows none.
func PrintedExpansionSymbols(g *game.Game, controller uuid.UUID) []string {
	var out []string
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller != controller || c.Facts() == nil || c.Facts().SetCode == "" {
			continue
		}
		code := strings.ToLower(c.Facts().SetCode)
		if !slices.Contains(out, code) {
			out = append(out, code)
		}
	}
	return out
}

// ExpansionSymbolOption is the label under which a set is offered when a
// player is asked to choose a Magic set: its name and code.
func ExpansionSymbolOption(p *game.PrintedFacts) string {
	name := p.SetName
	if name == "" {
		name = p.SetCode
	}
	return name + " (" + strings.ToUpper(p.SetCode) + ")"
}
