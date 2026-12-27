package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Serpentine Basilisk — Creature — Basilisk {2}{G}{G}, 2/3 (Onslaught, S82, #5610):
//
//	"Whenever this creature deals combat damage to a creature, destroy that
//	 creature at end of combat.
//	 Morph {1}{G}{G}"
//
// Creepy Doll's damage trigger, which records the damaged creature as the
// object it was (CR 400.7), over Cockatrice's delayed destruction at the
// beginning of the end of combat step (CR 511.2): the creature is destroyed
// only if it is still that object on the battlefield. The face-down cast and
// the turn-up are the keyword's.
//
// No simplification.
func init() {
	const label = "Serpentine Basilisk — destroy that creature at end of combat"
	effects.Register(effects.Spec{
		OracleID:         "bf0f3d2a-6b6a-4822-888d-1d897a8b5aea",
		Name:             "Serpentine Basilisk",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{1}{G}{G}")},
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
			Effect: effects.ScheduleDestroyRecordedObjectAtEndOfCombat(label),
		}},
	})
}
