package cardse

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Earl of Squirrel — Creature — Squirrel Noble Advisor {4}{G}{G}, 4/4
// (Unsanctioned, gap7 f048, #6479):
//
//	"Squirrellink (Damage dealt by this creature also causes you to create
//	 that many 1/1 green Squirrel creature tokens.)
//	 Creature tokens you control are Squirrels in addition to their other
//	 creature types.
//	 Other Squirrels you control get +1/+1."
//
// The lord is Squirrel Sovereign's, read through the layers, so the tokens
// the second line makes Squirrels are pumped too. The second line is a layer 4
// subtype addition on every creature token you control. Squirrellink is the
// damage-linked tokens of lifelink's shape: one 1/1 green Squirrel for each
// point of damage this creature deals, to a player or a permanent, combat or
// not. The engine has no hook inside the damage event for a created-object
// result, so it is a trigger on each damage event of this creature, made as
// that event is processed: the count is the damage actually dealt (CR 120.3)
// and the controller is the creature's controller then.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "edc4d1fb-f482-4f2b-985e-1e4d5941e574",
		Name:         "Earl of Squirrel",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Label: "Creature tokens you control are Squirrels in addition to their other creature types.",
				Layer: game.Layer4Type,
				// #10321: only a creature type is added.
				AddsSubtypes: []string{"Squirrel"},
				AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return target != nil && source != nil && target.Controller == source.Controller && target.IsToken() && target.IsCreature()
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					if !slices.Contains(c.Subtypes, "Squirrel") {
						c.Subtypes = append(c.Subtypes, "Squirrel")
					}
				},
			},
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Squirrel"}, Others: true, YoursOnly: true}, 1, 1),
		},
		Triggered: []game.TriggeredAbility{
			effects.WithDamageBySelf(effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Source == source.InstanceID && ev.Amount > 0
			}, "Earl of Squirrel — squirrellink: create that many 1/1 green Squirrel creature tokens",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					return effects.CreateToken{Template: effects.TokenCard("1/1 green Squirrel"), N: item.Trigger.Event.Amount}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}
