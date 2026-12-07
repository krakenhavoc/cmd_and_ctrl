package cardsg

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gallery of Legends — Artifact — Attraction (Unfinity, GAP8 batch g009,
// #6479):
//
//	"Visit — Exile cards from the top of your library until you exile a
//	 nonland card, then choose a legendary creature card name with the same
//	 mana value as that card. Create a token that's a copy of the card with
//	 the chosen name. That token gains haste. Exile it at the beginning of
//	 the next end step."
//
// The visit walks the library into exile until a nonland card (the shared
// keyed mill-until, UntilNonland), then asks its controller to choose among
// the catalog's legendary creature cards with that card's mana value: the
// closed vocabulary of seam S8-03, since the card named is copied and the
// owner's Q2 a makes the C2 catalog the pool of cards from outside the game.
// The token is a copy of that card's catalog template (CR 707.2, 707.13) with
// haste, exiled by a delayed trigger at the beginning of the next end step
// (Mimic Vat's shape). A library with no nonland card, or a mana value no
// catalog legend has, makes nothing. The lights vary by printing and come
// from the card. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "11c5785f-9c14-4d82-9810-3ed827796771",
		Name:         "Gallery of Legends",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Visit("Gallery of Legends", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return g.MillToZoneKeyedForEffect(ctx.Controller(), 0, game.ZoneExile, effects.UntilNonland, ctx.Tail(galleryOfLegendsExiled))
			}),
		},
	})
}

// galleryOfLegendsLegend is "a legendary creature card" of the vocabulary.
func galleryOfLegendsLegend() game.CatalogCardFilter {
	return game.CatalogCardFilter{CardType: "creature", Supertype: "legendary"}
}

// galleryOfLegendsExiled is told the cards exiled; the nonland one's mana
// value sets the vocabulary. An on-disk key: never renamed, never reused.
var galleryOfLegendsExiled = effects.CardTail("exile-until-nonland/gallery-of-legends", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok || c.IsLand() {
			continue
		}
		mv, _ := c.ParsedManaValue()
		f := galleryOfLegendsLegend()
		f.ManaValue, f.HasManaValue = mv, true
		effects.ChooseCatalogCardName(ctx, f,
			"Gallery of Legends — choose a legendary creature card name with mana value "+strconv.Itoa(mv),
			ctx.Tail(galleryOfLegendsNamed))
		return nil
	}
	return nil
})

// galleryOfLegendsNamed makes the hasty token and schedules its exile. An
// on-disk key: never renamed, never reused.
var galleryOfLegendsNamed = effects.CardTail("card-name/gallery-of-legends-copy", func(ctx *effects.Context, o game.TailOutcome) error {
	t, ok := effects.CatalogTemplateNamed(o.Tail.Word, galleryOfLegendsLegend())
	if !ok {
		return nil
	}
	return effects.CreateTokenCopyOfTemplateExiledAtNextEndStep(ctx, ctx.Controller(), t, effects.TokenCopyGainsHaste,
		"Gallery of Legends — exile the token")
})
