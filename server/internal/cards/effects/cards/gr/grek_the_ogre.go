package cardsgr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grek the Ogre — Legendary Creature — Ogre {3}{G}{G}, 4/4 (Unknown Event
// playtest):
//
//	"Grek gets +1/+1 for each differently named token among permanents you
//	 control.
//	 Whenever Grek attacks, create one of the following at random you don't
//	 already control: a 1/1 green Donkey creature token, a 2/2 white Cat
//	 creature token, a 3/3 green Ogre Noble token, a Swamp token, a Food
//	 token, or a Gold token."
//
// S82 seam S8-36 (#6479, Q18 (a)): the Donkey, the Ogre Noble (a 3/3 green
// Ogre Noble creature) and the Swamp (a land with the Swamp type, which taps
// for {B}, CR 305.6) are tokens its own text describes; the Cat, the Food
// and the Gold are the printed ones. "You don't already control" leaves out
// each kind you control a token of (by name) as the trigger resolves, and
// the pick among the rest is from the keyed random stream; with all six
// controlled, nothing is created. The bonus counts the distinct names of
// the tokens you control.
//
// No simplification.
func init() {
	const oracle = "7bcd54d8-8b36-4623-87fc-ff630280fa12"
	options := []game.Card{
		effects.SelfDefinedTokenRow("1/1 green Donkey", oracle),
		effects.TokenCard("2/2 white Cat"),
		effects.SelfDefinedTokenRow("3/3 green Ogre Noble", oracle),
		effects.SelfDefinedTokenRow("colorless Swamp land", oracle),
		effects.FoodToken(),
		effects.GoldToken(),
	}
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Grek the Ogre",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "Grek gets +1/+1 for each differently named token among permanents you control.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.ThisPermanent,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := len(grekTokenNames(g, source.Controller))
				c.Power += n
				c.Toughness += n
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Grek the Ogre — create one of the listed tokens at random you don't already control",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					have := grekTokenNames(g, ctx.Controller())
					var avail []game.Card
					for _, o := range options {
						if !have[o.Name] {
							avail = append(avail, o)
						}
					}
					if len(avail) == 0 {
						return nil
					}
					pick := avail[g.ChooseIndexAtRandomForEffect(effects.RandomDraw(ctx), len(avail))]
					return g.CreateTokenForEffect(ctx.Controller(), ctx.TextToken(pick), 1)
				}),
		},
	})
}

// grekTokenNames is the set of names of the tokens `player` controls.
func grekTokenNames(g *game.Game, player uuid.UUID) map[string]bool {
	out := map[string]bool{}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == player && c.IsToken() && c.Name != "" {
			out[c.Name] = true
		}
	}
	return out
}
