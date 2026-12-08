package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Disciple of Vess — {2}{B}{B} Legendary Creature — Human Cleric 2/2
// (Unknown Event, GAP8 batch g011, #6479):
//
//	"Whenever The Disciple of Vess attacks, you may put a planeswalker card
//	 from your hand onto the battlefield. If you don't, create a token that's
//	 a copy of a Liliana planeswalker chosen at random."
//
// The attack trigger offers the planeswalker cards in hand ("you may", a
// pick with a floor of zero). The rider is the put's keyed tail: when no
// permanent arrived (declined, none in hand, or the entry replaced away),
// one catalog Liliana planeswalker card is drawn on the keyed pick stream
// (seam S8-03; the owner's Q2 a makes the C2 catalog the pool) and a token
// copy of it is created (CR 707.2), entering with its printed loyalty
// (CR 306.5b). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "85b2dcd3-a364-4da2-a46d-f2c6c268b48f",
		Name:         "The Disciple of Vess",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("The Disciple of Vess — you may put a planeswalker card from your hand onto the battlefield; if you don't, create a token that's a copy of a Liliana planeswalker chosen at random",
				func(g *game.Game, item *game.StackItem) error {
					return effects.PutFromHandOntoBattlefield{
						Match:    effects.Planeswalker(),
						Optional: true,
						Label:    "The Disciple of Vess — you may put a planeswalker card from your hand onto the battlefield",
						ThenTail: theDiscipleOfVessIfYouDont,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// theDiscipleOfVessIfYouDont is "if you don't": a Liliana token copy when
// nothing was put. An on-disk key: never renamed, never reused.
var theDiscipleOfVessIfYouDont = effects.PutFromHandTail("the-disciple-of-vess/if-you-dont", func(ctx *effects.Context, res effects.PutFromHandResult) error {
	if len(res.EnteredAll) > 0 {
		return nil
	}
	return effects.CreateTokenCopyOfRandomCatalogCard(ctx, game.CatalogCardFilter{CardType: "planeswalker", Subtype: "Liliana"})
})
