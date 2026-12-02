package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kuro, Pitlord — Legendary Creature — Demon Spirit {6}{B}{B}{B}, 9/9
// (Champions of Kamigawa, #5603):
//
//	"At the beginning of your upkeep, sacrifice Kuro unless you pay
//	 {B}{B}{B}{B}.
//	 Pay 1 life: Target creature gets -1/-1 until end of turn."
//
// The upkeep trigger is the shared "sacrifice unless you pay" row
// (UpkeepSacrificeUnlessYouPay). The life payment is a cost paid as the
// ability is activated (CR 118.4), repeatable, and the -1/-1 lands on any
// creature picked as it goes on the stack; one that has left by resolution
// gets nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c80a7d22-076a-4fd7-bcf4-4769143647f0",
		Name:         "Kuro, Pitlord",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.UpkeepSacrificeUnlessYouPay("Kuro, Pitlord", "{B}{B}{B}{B}")},
		Activated: []effects.ActivatedAbility{{
			Label:   "Pay 1 life: Target creature gets -1/-1 until end of turn.",
			Purpose: game.Purpose{Targets: game.ForTargets(effects.HarmUntilEOT(0, -1, -1))},
			Cost:    effects.PayLife(1),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if id, ok := effects.B16FirstLegalTargetCard(ctx); ok {
					return effects.BoostUntilEOT{Target: id, Power: -1, Toughness: -1, Label: "Kuro, Pitlord — -1/-1 until end of turn"}.Apply(ctx)
				}
				return nil
			},
		}},
	})
}
