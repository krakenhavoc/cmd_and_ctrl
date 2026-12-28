package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f195_helpers.go — shapes the Unknown Event playtest planes of GAP7
// batch f195 (seam S7-02, #6479) share. Append-only.

// LettersInNamesOfPermanentsYouControl is "the number of Ts among names of
// permanents you control" (Georgia Technical Institute): every occurrence of
// `letter`, case-insensitively (as CR 123.6d reads a name sticker's letters),
// in the name of each permanent `you` control, as the names stand in the layered
// view. A permanent with no name counts none. Read as the ability resolves.
func LettersInNamesOfPermanentsYouControl(g *game.Game, you uuid.UUID, letter rune) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller != you {
			continue
		}
		name := c.Effective().Name
		if name == "" {
			name = c.Name
		}
		n += game.StickerLetterCount(name, letter)
	}
	return n
}

// EachOpponentCreatesAFood is "each opponent creates a Food token".
func EachOpponentCreatesAFood(ctx *Context) error {
	for _, opp := range ctx.Opponents() {
		if err := (CreateToken{Controller: opp, Template: FoodToken(), N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// FoodsOnTheBattlefield is the number of Food permanents on the battlefield
// (any controller): Forbidden Peach Orchard's X, as `asker` (the
// ability's controller) reads a Food (S82 GAP12, Bin Chicken).
//
// `asker` also places the count: at an Emperor table it sees only the
// Foods within its range of influence (CR 801.11, #9490).
func FoodsOnTheBattlefield(g *game.Game, asker uuid.UUID) int {
	return CountSeenOnBattlefield(g, asker, func(c game.Card) bool { return FoodFor(g, asker, c) })
}

// F195WormToken is Forbidden Peach Orchard's "0/0 green Worm creature token with
// trample". No such token card was printed; the template follows the card's
// text. It has no ability of its own, so it needs no catalog key.
func F195WormToken() game.Card {
	return game.Card{
		Name:     "Worm",
		TypeLine: "Token Creature — Worm",
		Colors:   []string{"G"},
		Keywords: []string{"trample"},
	}
}

// RondvaartbootToken is Grachtengordel's "3/2 Rondvaartboot Vehicle artifact
// token with crew 1". No such token card was printed; the template follows the
// card's text.
func RondvaartbootToken() game.Card { return TokenFromCatalog(printedRondvaartbootToken) }

// printedRondvaartbootToken is that token as the card describes it. Its slug is
// an on-disk identity.
func printedRondvaartbootToken() TokenTemplate {
	return TokenTemplate{
		Slug: "rondvaartboot",
		Card: game.Card{
			Name:      "Rondvaartboot",
			TypeLine:  "Token Artifact — Vehicle",
			Power:     3,
			Toughness: 2,
		},
		Activated: []game.ActivatedAbilityShape{crewTokenAbility("Rondvaartboot", 1)},
		Text:      "Crew 1",
	}
}

// FloodCounter is the "flood" counter's kind (Grachtengordel).
const FloodCounter = "flood"

// CountersOfKindAmongPermanents is the number of counters of `kind` on every
// permanent on the battlefield, any controller ("a flood counter among
// permanents on the battlefield").
//
// `viewer` is the controller of the counting ability: at an Emperor table
// it sees only the permanents within its range of influence (CR 801.11,
// #9490).
func CountersOfKindAmongPermanents(g *game.Game, viewer uuid.UUID, kind string) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if g.SeesForEffect(viewer, &c) {
			n += c.Counters[kind]
		}
	}
	return n
}
