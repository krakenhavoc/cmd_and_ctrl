package cardsap

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aurification — Enchantment {2}{W}{W} (Onslaught, #5610):
//
//	"Whenever a creature deals damage to you, put a gold counter on it.
//	 Each creature with a gold counter on it is a Wall in addition to its
//	 other creature types and has defender. (Those creatures can't attack.)
//	 When this enchantment leaves the battlefield, remove all gold counters
//	 from all creatures."
//
// The damage trigger is Teysa's, pinned to the object that dealt it (CR 400.7):
// a creature that has since left or come back is not given a counter. The two
// static lines are one layer-4 row (a Wall, appended once, CR 205.3) and one
// layer-6 row (defender) over every creature that has a gold counter, any
// controller's. The leave trigger removes every gold counter from every
// creature as it resolves.
//
// No simplification.
func init() {
	const damageLabel = "Aurification — put a gold counter on that creature"
	effects.Register(effects.Spec{
		OracleID:     "3d98a656-1737-486f-9b25-449b7c871d1f",
		Name:         "Aurification",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			{
				Watches:   []game.EventKind{game.EventDealDamage},
				AppliesTo: effects.OldD039CreatureDealtDamageToYou,
				Key:       damageLabel,
				Build:     effects.BuildPinnedToEventSource(damageLabel),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ref := item.Params.Object
					if ref.ID == uuid.Nil {
						return nil
					}
					c, ok := effects.BattlefieldCardForEffect(g, ref.ID)
					if !ok || c.ObjectEpoch != ref.Epoch {
						return nil
					}
					return effects.AddCounter{Target: ref.ID, Kind: "gold", N: 1}.Apply(effects.NewContext(g, item))
				},
			},
			effects.WhenThisLeaves("Aurification — remove all gold counters from all creatures", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, c := range g.BattlefieldCardsForEffect() {
					if n := c.Counters["gold"]; c.IsCreature() && n > 0 {
						if err := (effects.AddCounter{Target: c.InstanceID, Kind: "gold", N: -n}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
					}
				}
				return nil
			}),
		},
		Static: effects.OnePrintedEffect("Each creature with a gold counter on it is a Wall in addition to its other creature types and has defender.",
			game.StaticAbility{
				Label: "Each creature with a gold counter on it is a Wall in addition to its other creature types.",
				Layer: game.Layer4Type,
				AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
					return effects.OldD039HasGoldCounter(target)
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					wall := source.TextSubtype("Wall")
					if !slices.Contains(c.Subtypes, wall) {
						c.Subtypes = append(c.Subtypes, wall)
					}
				},
			},
			game.StaticAbility{
				Label: "Each creature with a gold counter on it has defender.",
				Layer: game.Layer6Ability,
				AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
					return effects.OldD039HasGoldCounter(target)
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					effects.AppendKeywordsTo(c, []string{"defender"})
				},
			},
		),
	})
}
