package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Evil Eye of Urborg — Creature — Eye {4}{B}, 6/3 (Time Spiral, S82 OLD gap
// batch d095, #5596):
//
//	"Non-Eye creatures you control can't attack.
//	 Whenever this creature becomes blocked by a creature, destroy that
//	 creature."
//
// The first line is Evil Eye of Orms-by-Gore's layer 6 restriction, read through
// the layered subtypes (a changeling is an Eye). The trigger is one block event
// per blocker-attacker pair (CR 509.3d) with the Eye as the attacker, so it
// fires once for each creature that blocks it and destroys that one, if it is
// still on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "752b5a97-e2f7-43c0-b8c8-2c1efbbfbd2a",
		Name:         "Evil Eye of Urborg",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label: "Non-Eye creatures you control can't attack.",
			Layer: game.Layer6Ability,
			AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.Controller == source.Controller &&
					!effects.HasSubtype("Eye")(g, source.Controller, *target)
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Restrictions |= game.CantAttack
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBlock, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return source != nil && ev.Target == source.InstanceID && ev.CardID != uuid.Nil
			}, "Evil Eye of Urborg — destroy that creature", effects.OldD095DestroyTheBlocker),
		},
	})
}
