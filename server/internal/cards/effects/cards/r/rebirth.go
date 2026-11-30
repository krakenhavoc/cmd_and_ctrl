package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rebirth — Sorcery {3}{G}{G}{G} (Legends, S82 OLD batch 880, #5639):
//
//	"Remove this card from your deck before playing if you're not playing for
//	 ante.
//	 Each player may ante the top card of their library. If a player does, that
//	 player's life total becomes 20."
//
// An ante card, built with its ante text inert (#5724, CR 407; docs/adding-cards.md
// "Ante cards: built, with their ante text inert"). C2 has no ante zone, so no
// player antes anything, and "if a player does" never happens: the spell
// resolves and does nothing (CR 609.3). The deck-removal sentence is not an
// ability. This is how the card plays here, not a simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d17576b2-4a47-4848-8908-3152c8b4afe2",
		Name:         "Rebirth",
		Completeness: effects.CompletenessFull,
		OnResolve:    func(_ *game.StackItem, _ *effects.Context) error { return nil },
	})
}
