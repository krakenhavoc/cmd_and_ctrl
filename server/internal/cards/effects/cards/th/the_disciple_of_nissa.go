package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Disciple of Nissa — {2}{G} Legendary Creature — Elf Wizard 3/2
// (Unknown Event, GAP8 batch g010, #6479):
//
//	"Whenever the Disciple of Nissa attacks, you may pay {X}{X}{X}{G}{G}.
//	 When you do, create X tokens that are copies of different Nissa
//	 planeswalkers chosen at random. They each enter with an additional
//	 loyalty counter."
//
// The attack trigger asks for X and the payment as it resolves (MayPayX,
// CR 608.2d; three {X} in the cost, CR 107.3); paying it is "when you do", a
// reflexive trigger (CR 603.12) carrying X. That one draws X different
// Nissa planeswalker cards from the catalog on the keyed pick stream (seam
// S8-03; the owner's Q2 a makes the C2 catalog the pool), fewer when the
// catalog has fewer, and creates one token copy of each (CR 707.2) in one
// creation, each entering with one more loyalty counter than its printed
// loyalty (CR 306.5b, 122.6). X of 0 makes nothing. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "848f9062-298d-4faf-84aa-702474e0c549",
		Name:         "The Disciple of Nissa",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("The Disciple of Nissa — you may pay {X}{X}{X}{G}{G}; when you do, create X tokens that are copies of different Nissa planeswalkers chosen at random",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayPayX{
						Cost:  "{X}{X}{X}{G}{G}",
						Label: "The Disciple of Nissa",
						Buys:  "create X tokens that are copies of different Nissa planeswalkers chosen at random",
						Goal:  effects.XAsHighAsYouCan,
						Then:  theDiscipleOfNissaPaid,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// theDiscipleOfNissaPaid is "when you do": the reflexive trigger, told X.
// An on-disk key: never renamed, never reused.
var theDiscipleOfNissaPaid = effects.PayUnlessBranches("pay-unless/the-disciple-of-nissa-walkers",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		if r.Number <= 0 {
			return nil
		}
		return effects.ReflexiveTrigger{
			Label:  "The Disciple of Nissa — create X tokens that are copies of different Nissa planeswalkers chosen at random",
			Body:   theDiscipleOfNissaBody,
			Params: game.EffectParams{Amount: r.Number},
		}.Apply(ctx)
	}, nil)

var theDiscipleOfNissaBody = game.ReflexiveBody("the-disciple-of-nissa/walkers", func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
	return effects.CreateTokenCopiesOfRandomCatalogCards(effects.NewContext(g, item),
		game.CatalogCardFilter{CardType: "planeswalker", Subtype: "Nissa"}, p.Amount,
		map[string]int{game.CounterLoyalty: 1})
}, nil)
