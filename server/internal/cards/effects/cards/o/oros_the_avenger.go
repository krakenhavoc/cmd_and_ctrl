package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Oros, the Avenger — Legendary Creature — Dragon {3}{R}{W}{B}, 6/6 (Commander
// 2011, S82 OLD gap batch c018, #5574):
//
//	"Flying
//	 Whenever Oros deals combat damage to a player, you may pay {2}{W}. If you
//	 do, Oros deals 3 damage to each nonwhite creature."
//
// Rith, the Awakener's pay-on-damage trigger: the payment is asked as the
// ability resolves (CR 603.5, MayPay) and the damage is its paid branch. Oros
// deals one instance of damage (CR 615.8) to every creature that is not white,
// whoever controls it. He is red, white and black, so he is white and is spared.
//
// No simplification.
func init() {
	const name = "Oros, the Avenger"
	effects.Register(effects.Spec{
		OracleID:        "454b898f-b134-4d63-ae7b-1e736964cd48",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Purpose:         game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 3, Partial: true}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAPlayer,
				name+" — you may pay {2}{W}; if you do, it deals 3 damage to each nonwhite creature",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayPay{
						Chooser:  item.Controller,
						Cost:     "{2}{W}",
						Question: name + " — pay {2}{W}?",
						Then:     orosPaid,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

var orosPaid = effects.PayUnlessBranches("pay-unless/oros-the-avenger-damage",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		return effects.DamageEachMatching(ctx, effects.And(effects.Creature(), effects.Not(effects.OfColor("W"))), 3)
	}, nil)
