package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Worldweave — Enchantment {2}{G} (Alchemy: Edge of Eternities, S82 GAP7
// batch f108, #6479):
//
//	"Whenever you cast a creature spell, seek a land card and put it onto
//	 the battlefield tapped."
//
// The seek (seek.go, seam S7-03) puts one random land card of the library
// onto the battlefield tapped, not searching or shuffling and not as a land
// drop (CR 305.4); nothing happens when the library holds no land.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c8e634a3-b250-480e-9136-f630444a63ce",
		Name:         "Worldweave",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.Creature(), "Worldweave — seek a land card and put it onto the battlefield tapped",
				effects.Do(effects.Seek{N: 1, Dest: game.ZoneBattlefield, Tapped: true, Match: func(c game.Card) bool { return c.IsLand() }})),
		},
	})
}
