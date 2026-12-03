package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Krosa — Plane — Dominaria (March of the Machine Commander, S82 gap7 f002,
// #6479):
//
//	"All creatures get +2/+2.
//	 Whenever chaos ensues, you may add {W}{U}{B}{R}{G}."
//
// A plane (ADR 0216 §6): the static is a layer-7c anthem over every creature
// on the battlefield, any player's, read from the command zone while the
// plane is face up (CR 901.7). The chaos ability (CR 311.7) is a "you may"
// asked as it resolves (CR 603.5); a yes adds the five mana to the planar
// controller's pool. It is a triggered ability, not a mana ability (CR
// 605.1b), so it uses the stack.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2732b605-7c88-4995-b46e-62dc09e68919",
		Name:         "Krosa",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.Labelled(effects.B16Anthem(func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsCreature() }, 2, 2),
				"All creatures get +2/+2."),
		},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.WheneverChaosEnsues("Krosa — you may add {W}{U}{B}{R}{G}",
				func(g *game.Game, item *game.StackItem) error {
					return g.AddManaForEffect(item.Controller, item.SourceCardID, "{W}{U}{B}{R}{G}")
				}), "Krosa — add {W}{U}{B}{R}{G}?"),
		},
	})
}
