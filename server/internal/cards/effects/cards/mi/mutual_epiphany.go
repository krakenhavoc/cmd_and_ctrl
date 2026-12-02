package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mutual Epiphany — Phenomenon (Planechase, GAP7 seam S7-01, #6479):
//
//	"When you encounter Mutual Epiphany, each player draws four cards.
//	 (Then planeswalk away from this phenomenon.)"
//
// A phenomenon (CR 312, ADR 0216 slice 5): each player draws four, in turn
// order from the active player (Winter, Misanthropic Guide's helper). The
// planar controller planeswalks away once it has resolved (CR 704.6f).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c871974e-54e6-411f-8408-3708823fa2df",
		Name:         "Mutual Epiphany",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("Mutual Epiphany — each player draws four cards", func(g *game.Game, item *game.StackItem) error {
				return effects.B05EachPlayerDraws(g, item, 4)
			}),
		},
	})
}
