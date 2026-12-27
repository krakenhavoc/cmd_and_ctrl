package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sagrada Familiar — Artifact Creature — Wall {3}, 0/5 (Unknown Event, S82 gap7
// f068, #6479):
//
//	"Reach, defender
//	 Commander spells you cast cost {1} less to cast.
//	 Whenever you cast a commander spell, create X 1/1 Stained Glass artifact
//	 creature tokens that are all colors, where X is the number of colors of that
//	 commander."
//
// A cost reduction over spells that are commanders (CR 903.3) cast by the
// Familiar's controller, and a cast trigger counting the colours of the commander
// spell as it was cast (read off the card wherever it is by the time the trigger
// resolves, its last values if it has left the stack). A colourless commander makes
// none.
//
// No simplification.
func init() {
	cheaper := effects.CostsLess(1, "Commander spells you cast cost {1} less to cast.", effects.YourSpell(),
		func(q game.CostQuery) bool { return q.Card.CommanderForEffect() })
	effects.Register(effects.Spec{
		OracleID:        "ba621907-7aaa-448a-8acc-5d28521eb581",
		Name:            "Sagrada Familiar",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach", "defender"},
		CostModifiers:   []game.CostModifier{cheaper},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.ACommander(), "Sagrada Familiar — create X 1/1 Stained Glass artifact creature tokens that are all colors, where X is the number of colors of that commander",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					spell, ok := g.LookupCardForEffect(ctx.Trigger().Event.CardID)
					if !ok {
						return nil
					}
					x := len(spell.Effective().Colors)
					if x <= 0 {
						return nil
					}
					return effects.CreateToken{Controller: item.Controller, Template: effects.TokenCard("1/1 white and blue and black and red and green Stained Glass artifact creature"), N: x}.Apply(ctx)
				}),
		},
	})
}
