package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Haunted Cadaver — Creature — Zombie {3}{B}, 2/2 (Onslaught, S82 gap batch d045,
// #5610):
//
//	"Whenever this creature deals combat damage to a player, you may sacrifice it.
//	 If you do, that player discards three cards.
//	 Morph {1}{B}"
//
// The "may" is asked as the trigger resolves (CR 603.5); the sacrifice is the
// Cadaver itself, and only if it did go to the graveyard does the damaged player
// (read off the damage event) choose and discard three cards (CR 701.9a). A
// Cadaver that has left already, or is a new object, is not sacrificed and
// nothing is discarded.
//
// No simplification.
func init() {
	const name = "Haunted Cadaver"
	effects.Register(effects.Spec{
		OracleID:         "7f46839f-175d-4292-8057-c3e0da206075",
		Name:             name,
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{1}{B}")},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAPlayer,
				name+" — you may sacrifice it; if you do, that player discards three cards",
				effects.SacrificeThisThen("then/haunted-cadaver-discard-three", func(ctx *effects.Context) error {
					return effects.DamagedPlayerDiscards(ctx.Game, ctx.Item, 3, name)
				})),
				name+" — sacrifice it?"),
		},
	})
}
