package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Soul Net — Artifact {1} (Limited Edition Alpha, S82 OLD batch 906, #5642):
//
//	"Whenever a creature dies, you may pay {1}. If you do, you gain 1 life."
//
// Blood Artist's any-creature death watcher (this one is not a creature
// and does not target) with the optional payment asked as the trigger
// resolves (Aerie Worshippers' MayPay). One trigger per creature, so a
// board wipe is as many offers; the controller pays {1} for each they want.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6021c2d6-d098-4de2-9c7e-4c571f9238f6",
		Name:         "Soul Net",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches:    []game.EventKind{game.EventLTB},
			LeaveWatch: game.LeaveWatch{Creature: true},
			AppliesTo: func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, ok := effects.DiedCreature(ev, g)
				return ok
			},
			Key: "Soul Net — you may pay {1}; if you do, you gain 1 life",
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.MayPay{
					Chooser:  item.Controller,
					Cost:     "{1}",
					Question: "Soul Net — pay {1} to gain 1 life?",
					Then:     soulNetPaid,
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

// soulNetPaid is the paid branch, keyed: an on-disk identity, never renamed,
// never reused.
var soulNetPaid = effects.PayUnlessBranches("pay-unless/s82-old-b906-soul-net-gain-life",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		return effects.GainLife{Amount: 1}.Apply(ctx)
	}, nil)
