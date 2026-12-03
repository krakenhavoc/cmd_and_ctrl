package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chittering Doom — Enchantment {3}{G} (Unfinity, S82 gap7 f026):
//
//	"Whenever you roll a 4 or higher on a die, create a 1/1 green Squirrel
//	 creature token."
//
// One trigger per die you roll: its result is the natural result plus the
// roll's modifier (CR 706.2), and an ignored roll never happened (CR 706.6)
// and a planar die has no number (CR 706.7), so neither triggers it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7db538a8-30ed-49d6-9104-d522da8f87ea",
		Name:         "Chittering Doom",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventRollDie, effects.YouRolledAtLeast(4),
				"Chittering Doom — create a 1/1 green Squirrel creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 green Squirrel"), N: 1})),
		},
	})
}
