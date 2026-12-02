package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Magus of the Tabernacle — Creature — Human Wizard {3}{W}, 2/6 (Time Spiral,
// #5595, S82 gap batch d083):
//
//	"All creatures have "At the beginning of your upkeep, sacrifice this creature
//	 unless you pay {1}.""
//
// The Tabernacle at Pendrell Vale's grant to every creature at the table (ADR
// 0093), sacrificing instead of destroying: the creature is the trigger's
// source, its controller is asked as the ability resolves, and a refusal, or an
// upkeep they cannot pay for, sacrifices it.
//
// No simplification.
func init() {
	const grant = "magus-of-the-tabernacle/upkeep-tax"
	effects.Register(effects.Spec{
		OracleID:     "8ab4d31e-7187-4ba1-97cb-1a0a11ab28bf",
		Name:         "Magus of the Tabernacle",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       grant,
			Triggered: []game.TriggeredAbility{effects.UpkeepSacrificeThisCreatureUnlessYouPay("Magus of the Tabernacle", "{1}")},
			Text:      "At the beginning of your upkeep, sacrifice this creature unless you pay {1}.",
		}},
		Static: []game.StaticAbility{effects.GrantAbilities(func(target *game.Card, _ *game.Game, _ *game.Card) bool {
			return target.IsCreature()
		}, grant)},
	})
}
