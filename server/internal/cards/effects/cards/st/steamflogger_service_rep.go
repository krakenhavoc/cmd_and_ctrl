package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Steamflogger Service Rep — Creature — Goblin Rigger {2}{G}, 1/1 (Unstable,
// S82 GAP7 f149, #6479):
//
//	"Whenever another Goblin you control enters, you may pay {1}. If you do,
//	 this creature assembles a Contraption. (Put the top card of your
//	 Contraption deck face up onto one of your sprockets.)"
//
// The payment is asked as the trigger resolves (MayPay) and only a paid {1}
// assembles. The creature is the one assembling, so as a Rigger each
// Steamflogger Boss you control doubles it (Assemble.ByThis).
//
// No simplification.
func init() {
	const label = "Steamflogger Service Rep — you may pay {1}; if you do, this creature assembles a Contraption"
	effects.Register(effects.Spec{
		OracleID:     "97644280-f612-4918-b076-69a20f0a9f3b",
		Name:         "Steamflogger Service Rep",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, true)
				return ok && effects.Subtype("Goblin")(g, source.Controller, c)
			}, label, func(g *game.Game, item *game.StackItem) error {
				return effects.MayPay{
					Chooser:  item.Controller,
					Cost:     "{1}",
					Question: "Steamflogger Service Rep — pay {1} to assemble a Contraption?",
					Then:     steamfloggerServiceRepPaid,
				}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}

// steamfloggerServiceRepPaid is the paid half. An on-disk key: never
// renamed, never reused.
var steamfloggerServiceRepPaid = effects.PayUnlessBranches("pay-unless/steamflogger-service-rep-assemble",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		return effects.Assemble{N: 1, ByThis: true}.Apply(ctx)
	}, nil)
