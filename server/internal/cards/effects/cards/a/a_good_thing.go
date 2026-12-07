package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// A Good Thing — Enchantment {4}{W}{B} (Mystery Booster 2 playtest, S82
// S9-20, #6479):
//
//	"Spells and abilities you control can't destroy, exile, target, or
//	 cause you to sacrifice A Good Thing.
//	 At the beginning of your upkeep, double your life total. Then, if you
//	 have 1,000 or more life, you lose the game."
//
// The first line is one layer-6 static on itself: the engine's bar on its
// controller's own effects (Characteristic.BarsControllersEffects,
// self_effects_bar.go), read by the destroy, exile and sacrifice routes
// against the resolving spell or ability's controller (a cost is not barred),
// and a targeting bar on spells and abilities its controller controls
// (SourceTargetingBar.ControllersOwn). "You" is its controller as the layers
// leave it. The upkeep trigger doubles its controller's life total (CR
// 701.10d) and then checks the total once.
//
// No simplification.
func init() {
	const bar = "Spells and abilities you control can't destroy, exile, target, or cause you to sacrifice A Good Thing."
	effects.Register(effects.Spec{
		OracleID:     "9cfdc604-71de-44e4-8ba7-2a3ee03aab68",
		Name:         "A Good Thing",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     bar,
			Layer:     game.Layer6Ability,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.BarsControllersEffects = true
				c.TargetingBars = append(c.TargetingBars, game.SourceTargetingBar{
					Label: bar, ControllersOwn: true, Spells: true, Abilities: true,
				})
			},
		}},
		Triggered: []game.TriggeredAbility{effects.AtYourUpkeep(
			"A Good Thing — double your life total, then if you have 1,000 or more life, you lose the game",
			func(g *game.Game, item *game.StackItem) error {
				if err := effects.DoubleLifeTotal(g, item.SourceCardID, item.Controller); err != nil {
					return err
				}
				if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Life >= 1000 {
					_, err := g.LoseTheGameForEffect(item.Controller, item.SourceCardID)
					return err
				}
				return nil
			})},
	})
}
