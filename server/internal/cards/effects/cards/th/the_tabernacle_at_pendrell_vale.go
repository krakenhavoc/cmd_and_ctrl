package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Tabernacle at Pendrell Vale — Legendary Land (Legends, S82 OLD batch 881, #5639):
//
//	"All creatures have "At the beginning of your upkeep, destroy this
//	 creature unless you pay {1}.""
//
// A layer-6 grant of a catalog bundle (ADR 0093) to every creature on the
// battlefield, whoever controls it: each creature's controller is asked for
// {1} at their own upkeep, and a decline or an unaffordable payment destroys
// that creature (not the land).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "69b409b3-fa16-4c79-8b46-215a7036ed46",
		Name:         "The Tabernacle at Pendrell Vale",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       tabernacleUpkeepTax,
			Triggered: []game.TriggeredAbility{effects.OldB881UpkeepDestroyUnlessPay("This creature", "{1}")},
			Text:      "At the beginning of your upkeep, destroy this creature unless you pay {1}.",
		}},
		Static: []game.StaticAbility{effects.GrantAbilities(tabernacleAllCreatures, tabernacleUpkeepTax)},
	})
}

// tabernacleUpkeepTax is the granted bundle's key. An on-disk key.
const tabernacleUpkeepTax = "the-tabernacle-at-pendrell-vale/upkeep-tax"

// tabernacleAllCreatures is "All creatures".
func tabernacleAllCreatures(target *game.Card, _ *game.Game, _ *game.Card) bool {
	return target.IsCreature()
}
