package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Bowling Team — Creature — Goblin {3}{R}, 1/1 (Unglued, S82 GAP11
// k005, #6479):
//
//	"If this creature would deal damage to a permanent or player, it deals
//	 that much damage plus the result of a six-sided die roll to that
//	 permanent or player instead."
//
// A CR 614.1a replacement on every damage event this creature is the
// source of, combat and noncombat alike. The die is rolled by its
// controller as the replacement applies (S11-05, game/damage_roll.go):
// through the one dice door, so a replacement of the roll applies and a
// roll that asks a question pauses the damage until it is answered. It
// applies only to damage the creature would really deal (CR 120.8: a
// source that would deal 0 deals none, so there is nothing to add to).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "29d6b745-97be-4f38-88f7-9408302aae74",
		Name:         "Goblin Bowling Team",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			RowLabel: "If this creature would deal damage, it deals that much plus a six-sided die roll instead",
			Label:    "Goblin Bowling Team: that much damage plus a six-sided die roll",
			Watches:  []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return src != nil && ev.Kind == game.RepEventDamage && ev.DamageAmount > 0 && ev.Source == src.InstanceID
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			DamageRoll: &game.DamageRoll{Sides: 6, N: 1},
		}},
	})
}
