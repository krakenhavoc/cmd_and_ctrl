package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Drinker of Sorrow — Creature — Horror {2}{B}, 5/3 (Legions, S82 gap batch
// d032, #5609):
//
//	"This creature can't block.
//	 Whenever this creature deals combat damage, sacrifice a permanent."
//
// Whatever it deals combat damage to, and to however many at once, is one event
// and one trigger (CR 510.2, 603.2c: OncePerBatch); its controller sacrifices a
// permanent of their choice as it resolves, the Drinker itself included
// (CR 701.21a).
//
// No simplification.
func init() {
	const label = "Drinker of Sorrow — sacrifice a permanent"
	effects.Register(effects.Spec{
		OracleID:     "6208534d-e7c7-43ef-b8b2-fea1d82459e8",
		Name:         "Drinker of Sorrow",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.RestrictSelf(game.CantBlock)},
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatch(effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Combat && ev.Amount > 0 && ev.Source == source.InstanceID
			}, label, func(g *game.Game, item *game.StackItem) error {
				g.PlayerSacrificesForEffect(item.SourceCardID, item.Controller, nil, label)
				return nil
			})),
		},
	})
}
