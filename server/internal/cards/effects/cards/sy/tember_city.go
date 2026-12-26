package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tember City — Plane — Kinshala (Planechase Anthology):
//
//	"Whenever a player taps a land for mana, Tember City deals 1 damage
//	 to that player.
//	 Whenever chaos ensues, each other player sacrifices a nonland
//	 permanent of their choice."
//
// The first ability is a triggered ability on a mana ability being
// activated (Price of Glory's shape), so it uses the stack; the damage
// goes to the player who tapped the land, as the plane is the source.
// The chaos ability is an edict over every player but the planar controller
// ("each other player": CR 901.6), each choosing their own.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bbb1d13c-a3ce-4151-883a-cce9bbd584d0",
		Name:         "Tember City",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			{
				Watches: []game.EventKind{game.EventManaAbilityActivated},
				AppliesTo: func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
					return effects.B20LandTappedForMana(ev, g)
				},
				Key: "Tember City — 1 damage to the player who tapped a land for mana",
				// tap55 (#8386, #8387): the auto-tapper ranks this tap as it costs.
				TapToll: game.TapToll{Damage: 1},
				Effect: func(g *game.Game, item *game.StackItem) error {
					player := item.Trigger.Event.Actor
					if p := g.PlayerByIDForEffect(player); p == nil || p.Eliminated {
						return nil
					}
					return effects.DealDamage{Source: item.SourceCardID, Target: player, Amount: 1}.Apply(effects.NewContext(g, item))
				},
			},
			effects.TriggerEdictOf(game.EdictOpponents, effects.WheneverChaosEnsues("Tember City — each other player sacrifices a nonland permanent",
				func(g *game.Game, item *game.StackItem) error {
					return effects.EachPlayerSacrifices{ExceptController: true, Match: effects.Nonland(), Label: "a nonland permanent"}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}
