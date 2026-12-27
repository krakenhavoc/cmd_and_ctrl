package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mephitic Ooze — Creature — Ooze {4}{B}, 0/5 (Darksteel, S82 OLD gap batch
// d065, #5605):
//
//	"This creature gets +1/+0 for each artifact you control.
//	 Whenever this creature deals combat damage to a creature, destroy that
//	 creature. The creature can't be regenerated."
//
// Akiri's power static over the artifacts its controller controls, and
// Phage the Untouchable's trigger: the damaged creature is named as the object
// it was when the damage was dealt (CR 510.2), so one that left and returned is
// not destroyed, and the destruction ignores regeneration (CR 701.19c).
//
// No simplification.
func init() {
	const destroyLabel = "Mephitic Ooze — destroy the creature it dealt combat damage to; it can't be regenerated"
	effects.Register(effects.Spec{
		OracleID:     "230e0bf3-3f17-4968-8723-3fb6a0909816",
		Name:         "Mephitic Ooze",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "This creature gets +1/+0 for each artifact you control.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				c.Power += effects.ArtifactsControlledBy(g, source)
			},
		}},
		Triggered: []game.TriggeredAbility{{
			Watches:     []game.EventKind{game.EventDealDamage},
			DamageWatch: game.DamageWatch{CombatOnly: true},
			AppliesTo:   effects.ThisDealtCombatDamageToACreature,
			Key:         destroyLabel,
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
				item := game.NewTriggeredItem(source, destroyLabel)
				item.Params.Object = effects.DamagedCreatureRef(g, ev.Target)
				return item
			},
			Effect: effects.OldC003DestroyDamagedCreatureNoRegeneration,
		}},
	})
}
