package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Traveling Postman — Legendary Creature — Human Artist {1}{U}{R}{W},
// 3/4 (Unknown Event, S82 GAP10 j012, seam S10-11, #6479):
//
//	"Flying
//	 Whenever The Traveling Postman deals combat damage to a player, choose
//	 Magic cards at random until you find one that creates a token other
//	 than a copy. Create a token of the type of your choice that card can
//	 create. (Many Magic search engines have "random card" functions.)"
//
// The cards are chosen from the C2 catalog, the pool every random card is
// drawn from (owner answer Q2 (a), random_catalog_card.go), from the keyed
// pick stream, so an undo or a restore draws the same ones. Each is checked
// as it is drawn: it "creates a token other than a copy" when Scryfall's
// all_parts links it to a printed token that is no copy (seam S10-11) and
// that token is one the catalog makes (a C2 template, or a vanilla token
// built from its printed characteristics; printed_token_match.go). A card
// that fails is set aside and another drawn, until one passes or none is
// left. The tokens of the type that card can create are offered by name;
// with one, it is created without asking.
//
// No simplification.
func init() {
	const name = "The Traveling Postman"
	effects.Register(effects.Spec{
		OracleID:        "56df525a-f93c-40f7-b915-327b7d3dfca2",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer(
				name+" — choose cards at random until one creates a token other than a copy; create a token of a type it can create",
				travelingPostmanFind),
		},
	})
}

// travelingPostmanFind draws catalog cards until one creates a token the
// catalog can make, then creates it or asks which.
func travelingPostmanFind(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	draw := game.RandomDraw{Player: item.Controller, Source: item.SourceCardID}
	var setAside []string
	for {
		found, ok := g.RandomCatalogCardForEffect(draw, game.CatalogCardFilter{CreatesTokenOtherThanCopy: true, NotOracleIDs: setAside})
		if !ok {
			return nil
		}
		types := effects.TokenTypesACardCanCreate(found.OracleID)
		if len(types) == 0 {
			setAside = append(setAside, found.OracleID)
			continue
		}
		if len(types) == 1 {
			return effects.CreateToken{Template: types[0].Card, N: 1}.Apply(ctx)
		}
		opts := make([]game.ChoiceOption, 0, len(types))
		words := []string{found.OracleID}
		for _, m := range types {
			opts = append(opts, game.ChoiceOption{Label: "Create a " + effects.DescribeTokenType(m.Card)})
			words = append(words, m.ID)
		}
		return effects.PickOption{
			Question: "The Traveling Postman found " + found.Name + " — create a token of the type of your choice that card can create",
			Options:  opts,
			ThenKey:  travelingPostmanCreate,
			Words:    words,
		}.Apply(ctx)
	}
}

// travelingPostmanCreate creates the chosen type of token. An on-disk key:
// never renamed, never reused.
var travelingPostmanCreate = effects.OptionPickThen("option-pick/the-traveling-postman-token-type", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil || len(r.Words) < 2 || r.Index < 0 || r.Index+1 >= len(r.Words) {
		return nil
	}
	tok, ok := effects.TokenTypeACardCanCreate(r.Words[0], r.Words[r.Index+1])
	if !ok {
		return nil
	}
	return effects.CreateToken{Template: tok, N: 1, Controller: r.Chooser}.Apply(ctx)
})
