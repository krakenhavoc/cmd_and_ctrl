package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Abbot of the Sacred Meeple — Creature — Human Monk {1}{W}, 2/2 (Mystery
// Booster 2 playtest, #5465):
//
//	"Sinecure (This creature can occupy a space two spaces higher on the
//	 Monk Track than its power.)
//	 Once on each of your odd-numbered (beige) production phases, you may
//	 spend two additional sheep when constructing a building. If you do, you
//	 may activate the lesser production ability of any building of prestige
//	 5 or lower you control. Exceptions: Apiary, Cobbler (but not
//	 Shoemaker), Wainwright."
//
// Both abilities are written for a board game, not for Magic. A game of
// Magic has no Monk Track, no production phases, no sheep and no buildings
// (CR 500.1 lists every phase of a turn), so sinecure never has a space to
// change and the second ability's "once on each of your … production
// phases" never comes. Neither ability ever does anything in any game here,
// which is exactly what the printed card does in a game of Magic: a 2/2
// Human Monk for {1}{W}. Nothing is declared for them; the card still has
// both abilities (it is not a creature "with no abilities").
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9f318608-da70-438c-823a-a03b89d8c4ac",
		Name:         "Abbot of the Sacred Meeple",
		Completeness: effects.CompletenessFull,
	})
}
