package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gomif, Fast Racer — Legendary Creature — Human Pilot {U}{R}, */2 (Unknown Event
// playtest, gap7 f179, #6479):
//
//	"Start your engines!
//	 Gomif's power is equal to your speed.
//	 Your speed can increase beyond 4. (You're still at max speed at 4 or greater.)
//	 At the beginning of your end step, if an opponent lost life this turn, you may
//	 draw cards equal to your speed. If you do, discard two cards."
//
// The power is a characteristic-defining ability (CR 604.3, 613.4a) over the
// controller's speed. "Beyond 4" is Spec.SpeedUncapped (game/speed_uncapped.go):
// while Gomif is on the battlefield its controller's speed has no ceiling, and max
// speed stays "4 or greater". The end-step trigger has an intervening "if"
// (CR 603.4), checked as it triggers and as it resolves; the draw and the discard
// of two are one linked clause (Riddlesmith's MayChoice), the speed read as it
// resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "865a9402-b175-425d-9761-3964d1eb4bea",
		Name:            "Gomif, Fast Racer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{effects.StartYourEngines},
		SpeedUncapped:   true,
		Static: []game.StaticAbility{{
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			Label:     "Gomif's power is equal to your speed.",
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				c.Power = effects.YourSpeed(g, source.Controller)
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfYou("an opponent lost life this turn",
				func(g *game.Game, you uuid.UUID) bool { return effects.OpponentLifeLostThisTurn(g, you) > 0 },
				effects.AtYourEndStep("Gomif, Fast Racer — you may draw cards equal to your speed; if you do, discard two cards",
					func(g *game.Game, item *game.StackItem) error {
						return effects.MayChoice{
							Question: "Gomif, Fast Racer — draw cards equal to your speed, then discard two cards?",
							Draws:    effects.YourSpeed(g, item.Controller),
							YesLabel: "Draw",
							NoLabel:  "Decline",
							Then:     gomifDrawAnswer,
						}.Apply(effects.NewContext(g, item))
					})),
		},
	})
}

// gomifDrawAnswer is the "yes": draw cards equal to your speed, then discard two.
// Keyed (on disk): never renamed, never reused.
var gomifDrawAnswer = effects.MayYes("confirm/gomif-fast-racer-loot", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
	return effects.DrawThenDiscard(ctx.Game, ctx.Controller(), ctx.Source(), effects.YourSpeed(ctx.Game, ctx.Controller()), 2, "")
})
