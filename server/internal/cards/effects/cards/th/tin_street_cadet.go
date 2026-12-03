package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tin Street Cadet — Creature — Goblin {R}, 1/1 (Arena Beta, S82 gap7 f084,
// #6479):
//
//	"Whenever this creature becomes blocked, create a 1/1 red Goblin creature
//	 token."
//
// One trigger per time this creature becomes blocked (CR 509.1h), however many
// creatures block it. The token is the printed Goblin.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5697fe4c-9817-4c54-be6d-d0f73a7753c1",
		Name:         "Tin Street Cadet",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBecomesBlocked, effects.ThisBecameBlockedEvent,
				"Tin Street Cadet — create a 1/1 red Goblin creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 red Goblin"), N: 1})),
		},
	})
}
