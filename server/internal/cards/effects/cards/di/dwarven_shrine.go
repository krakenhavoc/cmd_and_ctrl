package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dwarven Shrine — Enchantment {1}{R}{R} (Odyssey, S82 gap batch d013, #5613):
//
//	"Whenever a player casts a spell, this enchantment deals X damage to that
//	 player, where X is twice the number of cards in all graveyards with the
//	 same name as that spell."
//
// Eidolon of the Great Revel's cast trigger on every spell. X is counted as the
// ability resolves (CR 608.2h): the spell's name is its last-known name from
// the trigger, so a spell that was countered in response, and so sits in a
// graveyard by then, counts itself. No damage when X is 0.
//
// No simplification.
func init() {
	const label = "Dwarven Shrine — damage to that player, twice the number of cards in all graveyards with the same name as that spell"
	effects.Register(effects.Spec{
		OracleID:     "ecf613a7-a3df-4da6-b3db-4626b5ae8df6",
		Name:         "Dwarven Shrine",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return source != nil
			}, label, func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil || item.Trigger.Event.Actor == uuid.Nil {
					return nil
				}
				name := ""
				if item.Trigger.Object != nil {
					name = item.Trigger.Object.Name
				}
				if name == "" {
					return nil
				}
				n := 0
				for _, p := range g.Seats {
					if p == nil || p.Graveyard == nil {
						continue
					}
					for _, c := range p.Graveyard.Cards {
						if c.Name == name {
							n++
						}
					}
				}
				if n == 0 {
					return nil
				}
				return effects.DealDamage{Source: item.SourceCardID, Target: item.Trigger.Event.Actor, Amount: 2 * n}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}
