package cardsgr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grachtengordel — Plane — Amsterdam (Unknown Event playtest, GAP7 seam S7-02;
// S82 GAP7 batch f195, #6479):
//
//	"When you planeswalk here, each player creates a 3/2 Rondvaartboot Vehicle
//	 artifact token with crew 1.
//	 All Vehicles have islandwalk and "Whenever this creature deals combat damage
//	 to a player, draw a card."
//	 Whenever chaos ensues, put a flood counter on target land. It becomes an
//	 Island in addition to its other types. Then draw a card for each flood
//	 counter among permanents on the battlefield."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. Each player, in
// turn order from the controller, creates the token under their own control.
// The static is Besieged Viking Village's shape: a layer-6 grant of one bundle
// (islandwalk and the draw trigger, whose "this creature" is the Vehicle that has
// it) to every Vehicle on the battlefield, whoever controls it, so a Vehicle that
// is not a creature has the abilities and uses them once it is crewed. "Becomes
// an Island in addition to its other types" has no stated duration, so it lasts
// as long as the land stays on the battlefield (CR 611.2a, 400.7), pinned to the
// object. The draw counts every flood counter on every permanent as the ability
// resolves, the new one included.
//
// No simplification.
func init() {
	const bundle = "grachtengordel/vehicles"
	allVehicles := func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.HasSubtype("Vehicle") }
	walk := effects.WhenYouPlaneswalkToThis("Grachtengordel — each player creates a 3/2 Rondvaartboot Vehicle artifact token with crew 1",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			for _, p := range effects.PlayersInTurnOrderFrom(g, item.Controller) {
				if err := (effects.CreateToken{Controller: p, Template: effects.RondvaartbootToken(), N: 1}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		})
	chaos := effects.Targeting(
		effects.WheneverChaosEnsues("Grachtengordel — put a flood counter on target land; it becomes an Island in addition to its other types; then draw a card for each flood counter among permanents",
			func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if id := effects.FirstLegalBattlefieldTarget(ctx); id != uuid.Nil {
					if err := (effects.AddCounter{Target: id, Kind: effects.FloodCounter, N: 1}).Apply(ctx); err != nil {
						return err
					}
					if err := (effects.ScopedEffectFor{
						Target:   id,
						Mods:     []game.Mod{game.AddSubtypesMod(ctx.TextSubtypes("Island")...)},
						Duration: g.PinnedTo(game.IndefiniteDuration(), id),
						Label:    "Grachtengordel — it becomes an Island in addition to its other types",
					}).Apply(ctx); err != nil {
						return err
					}
				}
				return effects.DrawCards{N: effects.CountersOfKindAmongPermanents(g, item.Controller, effects.FloodCounter)}.Apply(ctx)
			}),
		effects.TargetPermanent("target land", effects.Land()))
	effects.Register(effects.Spec{
		OracleID:     "41116c39-4be6-4b7d-a137-96efaa02a86f",
		Name:         "Grachtengordel",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: bundle,
			Triggered: []game.TriggeredAbility{
				effects.WheneverThisDealsCombatDamageToAPlayer("This creature — draw a card", effects.Do(effects.DrawCards{N: 1})),
			},
			Static: []game.StaticAbility{{
				Label: "Islandwalk",
				Layer: game.Layer6Ability,
				AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return source != nil && target.InstanceID == source.InstanceID
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Abilities = game.AppendKeywordAbility(c.Abilities, "islandwalk")
				},
			}},
			Text: "Islandwalk\nWhenever this creature deals combat damage to a player, draw a card.",
		}},
		Static:    []game.StaticAbility{effects.GrantAbilities(allVehicles, bundle)},
		Triggered: []game.TriggeredAbility{walk, chaos},
	})
}
