package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shaper Parasite — Creature — Illusion {1}{U}{U}, 2/3 (Onslaught, S82 gap
// batch c013, #5553):
//
//	"Morph {2}{U}
//	 When this creature is turned face up, target creature gets +2/-2 or
//	 -2/+2 until end of turn."
//
// The target is chosen as the trigger goes on the stack; the +2/-2 or -2/+2
// choice is made as it resolves, a two-way question (Brightling's), and applies
// to the target only if it is still legal (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "0f5da28f-b97c-45d5-87d4-b8ba8638ca8f",
		Name:             "Shaper Parasite",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisIsTurnedFaceUp("Shaper Parasite — target creature gets +2/-2 or -2/+2 until end of turn", func(g *game.Game, item *game.StackItem) error {
					return effects.MayChoice{
						Question: "Shaper Parasite — +2/-2 or -2/+2 until end of turn?",
						YesLabel: "+2/-2",
						NoLabel:  "-2/+2",
						Then:     shaperParasitePump,
					}.Apply(effects.NewContext(g, item))
				}),
				effects.TargetCreature("target creature")),
		},
	})
}

// shaperParasitePump is the choice: +2/-2 on a yes, -2/+2 on a no. An on-disk
// key: never renamed, never reused.
var shaperParasitePump = effects.MayYesNo("confirm/shaper-parasite-pump",
	func(ctx *effects.Context, _ game.ConfirmAnswer) error {
		return effects.BoostTargetUntilEOT("Shaper Parasite — +2/-2 until end of turn", 2, -2)(ctx.Game, ctx.Item)
	},
	func(ctx *effects.Context, _ game.ConfirmAnswer) error {
		return effects.BoostTargetUntilEOT("Shaper Parasite — -2/+2 until end of turn", -2, 2)(ctx.Game, ctx.Item)
	})
