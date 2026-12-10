package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Your Puny Minds Cannot Fathom — Scheme (Archenemy: Nicol Bolas, GAP7 batch
// f222, seam S7-19, #6479):
//
//	"When you set this scheme in motion, draw four cards. You have no maximum
//	 hand size until your next turn."
//
// Live Long and Prosper's pair: the draw, then a no-maximum hand size grant
// lasting until the archenemy's next turn begins (CR 402.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d218019c-b4e9-42d2-b060-a57ae4da7aa5",
		Name:         "Your Puny Minds Cannot Fathom",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("Your Puny Minds Cannot Fathom — draw four cards; no maximum hand size until your next turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.DrawCards{Player: item.Controller, N: 4}).Apply(ctx); err != nil {
						return err
					}
					return g.GrantHandSizeForEffect(item.Controller, game.HandSizeNoMaximum, 0,
						"Your Puny Minds Cannot Fathom — no maximum hand size", ctx.Source(),
						effects.DurationUntilYourNextTurn(ctx, item.Controller))
				}),
		},
	})
}
