package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// A Girl and Her Dogs — Creature — Human {4}{W}, 3/3 (Mystery Booster 2
// playtest):
//
//	"When A Girl and Her Dogs enters the battlefield and at the beginning of
//	 your upkeep, create a 1/1 white legendary Dog creature token and name
//	 it.
//	 Whenever A Girl and Her Dogs attacks, it gets +1/+1 until end of turn
//	 for each legendary creature you control."
//
// The first ability is one trigger with two conditions (Minsc & Boo's
// shape). As it resolves its controller names the Dog with the free-text
// card-name prompt (choose_card_name.go: any name, the suggestion list a
// convenience), and the token is created with that name, so the legend
// rule (CR 704.5j) reads it: two Dogs given one name are one too many,
// two given different names are not. The attack trigger counts the
// legendary creatures you control as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9dffded8-b11f-4460-97f0-f847dc92e41f",
		Name:         "A Girl and Her Dogs",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventETB, game.EventBeginUpkeep}, aGirlAndHerDogsMakesADog,
				"A Girl and Her Dogs — create a 1/1 white legendary Dog creature token and name it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					g.QueueCardNameChoiceKeyedForEffect(ctx.Controller(), ctx.Source(),
						"A Girl and Her Dogs — name the Dog", ctx.ItemTail(aGirlAndHerDogsNamed))
					return nil
				}),
			effects.WheneverThisAttacks("A Girl and Her Dogs — +1/+1 until end of turn for each legendary creature you control",
				func(g *game.Game, item *game.StackItem) error {
					n := effects.CountControlled(g, item.Controller, func(c game.Card) bool {
						return c.IsCreature() && c.HasSupertype("Legendary")
					})
					if n <= 0 {
						return nil
					}
					return effects.ThisGetsUntilEndOfTurn(n, n, "A Girl and Her Dogs — +1/+1 for each legendary creature you control")(g, item)
				}),
		},
	})
}

// aGirlAndHerDogsMakesADog is "when this enters and at the beginning of
// your upkeep".
func aGirlAndHerDogsMakesADog(ev game.Event, source *game.Card, c game.Characteristic, g *game.Game) bool {
	if ev.Kind == game.EventETB {
		return effects.Self(ev, source, c, g)
	}
	return effects.ByYou(ev, source, c, g)
}

// aGirlAndHerDogsNamed creates the Dog with the chosen name. An on-disk
// key.
var aGirlAndHerDogsNamed = effects.CardTail("card-name/a-girl-and-her-dogs-name-the-dog", func(ctx *effects.Context, o game.TailOutcome) error {
	dog := effects.TokenCard("1/1 white Legendary Dog")
	dog.Name = o.Tail.Word
	return effects.CreateToken{Template: dog, N: 1}.Apply(ctx)
})
