package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Leery Fogbeast — Creature — Beast {2}{G}, 4/2 (Onslaught, S82 gap batch d046,
// #5610):
//
//	"Whenever this creature becomes blocked, prevent all combat damage that would
//	 be dealt this turn."
//
// Port Inspector's once-per-attacker "becomes blocked" event, with Moment's
// Peace's fog (a CR 615.1 prevention effect for the rest of the turn).
//
// No simplification.
func init() {
	const name = "Leery Fogbeast"
	effects.Register(effects.Spec{
		OracleID:     "174dfb7f-fe1e-4089-80c4-1788a9307263",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBecomesBlocked, effects.ThisBecameBlockedEvent, name+" — prevent all combat damage that would be dealt this turn",
				func(g *game.Game, item *game.StackItem) error {
					return effects.PreventAllCombatDamageThisTurn{Label: name + ": prevent combat damage"}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
