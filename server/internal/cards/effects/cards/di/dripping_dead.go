package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dripping Dead — Creature — Zombie {4}{B}{B}, 4/1 (Legions, S82 gap batch
// d032, #5609):
//
//	"This creature can't block.
//	 Whenever this creature deals combat damage to a creature, destroy that
//	 creature. It can't be regenerated."
//
// Stinkweed Imp's trigger with the regeneration rider: it names the damaged
// creature as the object it was when the trigger is built, so one that died to
// the damage, or died and came back, is not destroyed again (CR 400.7).
//
// No simplification.
func init() {
	const label = "Dripping Dead — destroy the creature it dealt combat damage to; it can't be regenerated"
	effects.Register(effects.Spec{
		OracleID:     "bf0c85d7-16a0-46a5-a3a6-5591849bef60",
		Name:         "Dripping Dead",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.RestrictSelf(game.CantBlock)},
		Triggered: []game.TriggeredAbility{{
			Watches:     []game.EventKind{game.EventDealDamage},
			DamageWatch: game.DamageWatch{CombatOnly: true},
			AppliesTo:   effects.ThisDealtCombatDamageToACreature,
			Key:         label,
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
				item := game.NewTriggeredItem(source, label)
				item.Params.Object = effects.DamagedCreatureRef(g, ev.Target)
				return item
			},
			Effect: effects.OldC003DestroyDamagedCreatureNoRegeneration,
		}},
	})
}
