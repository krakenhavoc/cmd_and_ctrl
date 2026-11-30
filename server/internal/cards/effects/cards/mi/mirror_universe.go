package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mirror Universe — Artifact {6} (Legends, S82 OLD batch 880, #5639):
//
//	"{T}, Sacrifice this artifact: Exchange life totals with target opponent.
//	 Activate only during your upkeep."
//
// The tap and the sacrifice are costs; the exchange is Mister Negative's
// (ExchangeLifeTotals, CR 701.12 for the swap and CR 119.5 for the totals): each
// player gains or loses the difference, a replacement that stops one half stops
// that half. Timing is an activation condition: only during the controller's own
// upkeep.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8d231d2f-5274-4b55-8262-9eb95654d183",
		Name:         "Mirror Universe",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     "{T}, Sacrifice this artifact: Exchange life totals with target opponent. Activate only during your upkeep.",
			Cost:      effects.Plus(effects.TapCost(), effects.SacrificeThis()),
			Condition: effects.DuringYourUpkeep(),
			Targets:   effects.TargetPlayer("target opponent", effects.Opponent()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				victim, ok := effects.FirstLegalPlayerTarget(ctx)
				if !ok {
					return nil
				}
				return effects.ExchangeLifeTotals(ctx, item.Controller, victim)
			},
		}},
	})
}
