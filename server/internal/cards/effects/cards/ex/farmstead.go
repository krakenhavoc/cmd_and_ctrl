package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Farmstead — Enchantment — Aura {W}{W}{W} (Limited Edition Alpha, S82 OLD batch 895, #5642):
//
//	"Enchant land
//	 Enchanted land has 'At the beginning of your upkeep, you may pay {W}{W}. If you do, you gain
//	 1 life.'"
//
// The trigger is granted to the land (ADR 0093), so "your" is the land's controller, who is asked
// and who gains the life; it ends when the Aura does.
//
// No simplification.
func init() {
	const grant = "farmstead/upkeep-life"
	effects.Register(effects.Spec{
		OracleID:     "0d71b157-09a0-4fd4-beb9-103117a784ad",
		Name:         "Farmstead",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Triggered: []game.TriggeredAbility{
				effects.AtYourUpkeep("Farmstead — you may pay {W}{W}; if you do, you gain 1 life",
					func(g *game.Game, item *game.StackItem) error {
						return effects.MayPay{
							Chooser:  item.Controller,
							Cost:     "{W}{W}",
							Question: "Farmstead — pay {W}{W} to gain 1 life?",
							Then:     farmsteadPaid,
						}.Apply(effects.NewContext(g, item))
					}),
			},
			Text: "At the beginning of your upkeep, you may pay {W}{W}. If you do, you gain 1 life.",
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached(grant)},
	})
}

var farmsteadPaid = effects.PayUnlessBranches("pay-unless/farmstead-gain-life",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		return effects.GainLife{Player: r.Chooser, Amount: 1}.Apply(ctx)
	}, nil)
