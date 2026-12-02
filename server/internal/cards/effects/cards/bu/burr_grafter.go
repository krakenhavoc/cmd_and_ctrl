package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Burr Grafter — Creature — Spirit {3}{G}, 2/2 (Champions of Kamigawa, S82
// #5603):
//
//	"Sacrifice this creature: Target creature gets +2/+2 until end of turn.
//	 Soulshift 3"
//
// The sacrifice is the cost, so the ability resolves whether or not the Grafter
// is still anywhere (CR 602.2b); the pump is Agent of Shauku's target boost.
// Soulshift is the shared keyword body.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "eb527a7d-8957-4667-b50d-ed4398418664",
		Name:         "Burr Grafter",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this creature: Target creature gets +2/+2 until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 2, 2)),
			Cost:    effects.SacrificeThis(),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				return effects.BoostUntilEOT{Target: id, Power: 2, Toughness: 2, Label: "Burr Grafter — +2/+2"}.Apply(ctx)
			},
		}},
		Triggered: []game.TriggeredAbility{effects.Soulshift(3, "Burr Grafter")},
	})
}
