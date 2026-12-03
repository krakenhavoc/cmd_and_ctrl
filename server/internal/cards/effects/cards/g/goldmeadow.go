package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goldmeadow — Plane — Lorwyn (Planechase Anthology, S82 gap7, #6479):
//
//	"Whenever a land enters, that land's controller creates three 0/1 white
//	 Goat creature tokens.
//	 Whenever chaos ensues, create a 0/1 white Goat creature token."
//
// A plane (ADR 0216 §6). The tokens belong to the land's controller, not the
// planar controller: the controller is read off the entering land as the trigger
// is put together and carried on the item (Params.Player), so a land that has
// left by resolution still pays its controller (CR 603.10). The chaos ability
// (CR 311.7) makes one Goat for the planar controller.
//
// No simplification.
func init() {
	const landKey = "Goldmeadow — the land's controller creates three 0/1 white Goat creature tokens"
	effects.Register(effects.Spec{
		OracleID:     "f12400e5-8288-48e1-b3b7-0cc4f8d9ca67",
		Name:         "Goldmeadow",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			{
				Watches: []game.EventKind{game.EventETB},
				Key:     landKey,
				AppliesTo: func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
					_, ok := effects.B39LandEnteredController(ev, g)
					return ok
				},
				Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
					controller, ok := effects.B39LandEnteredController(ev, g)
					if !ok {
						return nil
					}
					item := game.NewTriggeredItem(source, landKey)
					item.Params.Player = controller
					return item
				},
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.CreateToken{Controller: item.Params.Player, Template: effects.TokenCard("0/1 white Goat"), N: 3}.Apply(effects.NewContext(g, item))
				},
			},
			effects.WheneverChaosEnsues("Goldmeadow — create a 0/1 white Goat creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("0/1 white Goat"), N: 1})),
		},
	})
}
