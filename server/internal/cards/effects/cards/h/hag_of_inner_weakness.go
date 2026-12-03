package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hag of Inner Weakness — Creature — Hag Warlock {2}{B}, 2/2 (Alchemy Horizons:
// Baldur's Gate, S82 GAP7 f086, #6479):
//
//	"At the beginning of your upkeep, target creature an opponent controls gets
//	 -2/-1 until your next turn."
//
// A targeted upkeep trigger (chosen as it goes on the stack) whose -2/-1 is
// Wasp, Shrinking Savior's record: it lasts until the controller's next turn
// begins (CR 611.2b) and a target that is illegal by resolution does nothing
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "051333e4-a826-46e8-a46e-1571078112fc",
		Name:         "Hag of Inner Weakness",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.AtYourUpkeep("Hag of Inner Weakness — target creature an opponent controls gets -2/-1 until your next turn",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						id, ok := effects.B16FirstLegalTargetCard(ctx)
						if !ok {
							return nil
						}
						return effects.ScopedEffectFor{
							Target:   id,
							Mods:     []game.Mod{game.ModifyPTMod(-2, -1)},
							Duration: effects.DurationUntilYourNextTurn(ctx, item.Controller),
							Label:    "Hag of Inner Weakness — -2/-1 until your next turn",
						}.Apply(ctx)
					}),
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls())),
		},
	})
}
