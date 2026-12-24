package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pay Tribute to Me — Scheme (Archenemy: Nicol Bolas, GAP7 batch f223, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, each opponent sacrifices a creature of
//	 their choice. If you control six or more lands, each opponent sacrifices
//	 another creature of their choice."
//
// Two edicts in printed order. The second is the continuation of the first,
// run once every opponent has answered and the first creatures have gone (CR
// 608.2c), and only if the archenemy controls six or more lands as it is
// performed; "another" is a second creature, the first being gone.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "28bb9ac8-400c-494a-be25-afb4b4bc8edd",
		Name:         "Pay Tribute to Me",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerEdictOf(game.EdictOpponents, effects.WhenYouSetThisSchemeInMotion("Pay Tribute to Me — each opponent sacrifices a creature; if you control six or more lands, each sacrifices another",
				func(g *game.Game, item *game.StackItem) error {
					return effects.EachPlayerSacrifices{
						ExceptController: true,
						Match:            effects.Creature(),
						Label:            "a creature",
						Keyed:            payTributeToMeSecond,
					}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}

// payTributeToMeSecond is the second edict, if the archenemy controls six or
// more lands. An on-disk key: never renamed, never reused.
var payTributeToMeSecond = effects.RegisterEdictThen("prompt-run/pay-tribute-to-me-second-edict", func(ctx *effects.Context, _ game.PromptedSacrifices) error {
	if effects.B03LandsControlled(ctx.Game, ctx.Controller()) < 6 {
		return nil
	}
	return effects.EachPlayerSacrifices{
		ExceptController: true,
		Match:            effects.Creature(),
		Label:            "another creature",
	}.Apply(ctx)
})
