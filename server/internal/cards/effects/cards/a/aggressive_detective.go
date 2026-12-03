package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aggressive Detective — Creature — Minotaur Detective {3}{R}, 4/4 (Unknown
// Event playtest, S82 GAP7 batch f238, seam S7-22, #6479):
//
//	"Whenever Aggressive Detective attacks, if all your commanders have
//	 been revealed, Aggressive Detective deals 2 damage to each opponent."
//
// An intervening "if" (CR 603.4), checked as the creature attacks and again
// as the ability resolves. "All your commanders have been revealed" is
// S7-22's CommandersAllRevealedForEffect: every commander begins the game
// face up in the command zone (CR 903.6), so it holds for every player in
// the game, including one with no commander. The damage is one event to
// each opponent still in the game.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4e12f860-0fa2-464e-bb51-b4c9c52cad6b",
		Name:         "Aggressive Detective",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfYou("all your commanders have been revealed",
				func(g *game.Game, you uuid.UUID) bool { return g.CommandersAllRevealedForEffect(you) },
				effects.WheneverThisAttacks("Aggressive Detective — if all your commanders have been revealed, it deals 2 damage to each opponent",
					effects.Do(effects.DamageEachOpponent{N: 2}))),
		},
	})
}
