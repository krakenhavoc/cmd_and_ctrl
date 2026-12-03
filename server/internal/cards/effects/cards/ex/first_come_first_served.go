package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// First Come, First Served — Enchantment {1}{W} (Unhinged, S82 f161, #6479):
//
//	"Each attacking or blocking creature with the lowest collector number
//	 among attacking or blocking creatures has first strike."
//
// The collector number is the printing's (game.PrintedFacts, S7-10), read as
// the number it starts with, so "104★" is 104. Only attacking or blocking
// creatures that have one are compared (a token has none); every creature
// tied for the lowest number has first strike, whoever controls it. It reads
// live combat state and wakes on declared attackers and blockers.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5bfb9729-607b-455c-bd97-60471072e8c0",
		Name:         "First Come, First Served",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:                    "Each attacking or blocking creature with the lowest collector number among attacking or blocking creatures has first strike.",
			Layer:                    game.Layer6Ability,
			DependsOnAttackingStatus: true,
			DependsOnEvents:          []game.EventKind{game.EventBlock},
			AppliesTo: func(target *game.Card, g *game.Game, _ *game.Card) bool {
				mine, ok := collectorNumberInCombat(target)
				if !ok || g.Battlefield == nil {
					return false
				}
				for i := range g.Battlefield.Cards {
					if n, ok := collectorNumberInCombat(&g.Battlefield.Cards[i]); ok && n < mine {
						return false
					}
				}
				return true
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Abilities = game.AppendKeywordAbility(c.Abilities, "first strike")
			},
		}},
	})
}

// collectorNumberInCombat is a creature's collector number when it is
// attacking or blocking and its printing has one.
func collectorNumberInCombat(c *game.Card) (int, bool) {
	if !c.IsCreature() || (c.AttackingTarget == uuid.Nil && c.BlockingTarget == uuid.Nil) {
		return 0, false
	}
	return effects.CollectorNumberValue(c)
}
