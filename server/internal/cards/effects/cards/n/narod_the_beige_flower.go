package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Narod, the Beige Flower — Legendary Creature — Plant Rogue {W}{U}{B}, 0/5
// (Mystery Booster 2 playtest card, S82 gap batch d136, #5465):
//
//	"Each creature assigns combat damage equal to its mana value rather than its
//	 power."
//
// The layer 6 "assigns combat damage equal to" flag the toughness cards use
// (Characteristic.DamageByManaValue, CR 510.1c), on every creature on the
// battlefield, Narod's own included. combatDamagePower reads it once, when the
// damage step snapshots each combatant's amount, so trample, deathtouch,
// lifelink and commander damage all use the mana value. Power is unchanged, and
// the mana value is the printed cost's (CR 202.3): zero for a token or a
// face-down creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f1922d10-aa31-4767-ba57-438825d451c0",
		Name:         "Narod, the Beige Flower",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Layer: game.Layer6Ability,
			Label: "Each creature assigns combat damage equal to its mana value rather than its power.",
			AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return target.IsCreature()
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.DamageByManaValue = true
			},
		}},
	})
}
