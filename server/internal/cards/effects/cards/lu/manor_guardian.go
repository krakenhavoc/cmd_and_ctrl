package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Manor Guardian — Creature — Demon {2}{B}, 4/3 (Jumpstart: Historic
// Horizons, S82 GAP7 batch f105, #6479):
//
//	"When Manor Guardian dies, each player seeks a nonland card with mana
//	 value 2 or less."
//
// Each player seeks for themselves, from their own library, active player
// first (SeekEachPlayer, seam S7-03). The quality is read on the card in the
// library, so a player with no nonland card of mana value 2 or less gets
// nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "05b4e715-49d6-4cc0-9ae5-70c41b7ab58c",
		Name:         "Manor Guardian",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Manor Guardian — each player seeks a nonland card with mana value 2 or less",
				effects.Do(effects.SeekEachPlayer{N: 1, Match: func(c game.Card) bool { return !c.IsLand() && c.ManaValue() <= 2 }})),
		},
	})
}
