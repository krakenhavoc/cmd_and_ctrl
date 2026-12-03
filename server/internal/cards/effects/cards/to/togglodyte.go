package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Togglodyte — Artifact Creature — Golem {3}, 4/4 (Unhinged, S82 gap batch
// f050, #6479):
//
//	"This creature enters turned on.
//	 Whenever a player casts a spell, toggle this creature's ON/OFF switch.
//	 As long as this creature is turned off, it can't attack or block, and
//	 prevent all damage it would deal."
//
// The switch is the per-object number the permanent keeps (Card.ChosenNumber,
// the family Minion of the Wastes stores its life paid in): 1 is ON, 0 is OFF,
// written as it enters (CR 614.12a), flipped by the cast trigger and cleared
// when the permanent leaves (CR 400.7), so a flickered Togglodyte comes back
// turned on and a copy of it enters turned on. Both "as long as" clauses read
// that number as the layers and the damage are worked out: a layer-6 static
// that can't attack or block, and a prevention of all damage the creature
// would deal.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7a50327b-c742-47ef-917d-2b712c47ad50",
		Name:         "Togglodyte",
		Completeness: effects.CompletenessFull,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			card.ChosenNumber = 1
			ctx.Game.SetChosenNumberForEffect(card.InstanceID, 1)
			return nil
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Kind == game.EventCast && ev.Actor != uuid.Nil
			}, "Togglodyte — toggle this creature's ON/OFF switch", func(g *game.Game, item *game.StackItem) error {
				g.SetChosenNumberForEffect(item.SourceCardID, 1-g.ChosenNumberOf(item.SourceCardID))
				return nil
			}),
		},
		Static: []game.StaticAbility{{
			Label: "As long as this creature is turned off, it can't attack or block.",
			Layer: game.Layer6Ability,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID && source.ChosenNumber == 0
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Restrictions |= game.CantAttack | game.CantBlock
			},
		}},
		Replacements: []game.ReplacementEffect{
			effects.PreventAllDamageDealtByThisWhile("Togglodyte — prevent all damage it would deal while it is turned off",
				func(src *game.Card) bool { return src.ChosenNumber == 0 }),
		},
	})
}
