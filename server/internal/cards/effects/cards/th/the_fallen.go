package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Fallen — Creature — Zombie {1}{B}{B}{B}, 2/3 (The Dark, S82 #5638):
//
//	"At the beginning of your upkeep, this creature deals 1 damage to each
//	 opponent and planeswalker it has dealt damage to this game."
//
// The engine keeps, on the dealing object, every player and permanent it
// has dealt damage to this game (game.DealtDamageThisGameForEffect, CR
// 400.7: a new object starts with none). The upkeep ability deals 1 to each
// opponent in that record and each planeswalker in it still on the
// battlefield as the same object, as one damage instance from this object
// (as it last existed, CR 608.2h, if it has left). A teammate or the
// controller is never an opponent, so damage it dealt to them is not
// returned.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "19348c1e-b683-4d2c-b4eb-82e538b314b0",
		Name:         "The Fallen",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, effects.ByYou,
				"The Fallen — 1 damage to each opponent and planeswalker it has dealt damage to this game",
				func(g *game.Game, item *game.StackItem) error {
					return effects.DamageEachOpponentAndPlaneswalkerItHasDamaged(effects.NewContext(g, item), 1)
				}),
		},
	})
}
