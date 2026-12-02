package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Painbringer — Creature — Human Minion {2}{B}{B}, 1/1 (Odyssey, S82 gap batch
// d018, #5613):
//
//	"{T}, Exile any number of cards from your graveyard: Target creature gets
//	 -X/-X until end of turn, where X is the number of cards exiled this way."
//
// The cards are the cost (CR 602.2b), named by the activator at announce; X is
// the number exiled (ExileXFromGraveyardAsCost), read back as the ability
// resolves. Exiling none is legal and gives -0/-0.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6ca49880-4e12-494b-b14e-e49385d0f7f5",
		Name:         "Painbringer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Exile any number of cards from your graveyard: Target creature gets -X/-X until end of turn, where X is the number of cards exiled this way.",
			Cost:    effects.Plus(effects.TapCost(), effects.ExileXFromGraveyardAsCost("any number of cards", nil)),
			Targets: effects.TargetCreature("target creature"),
			Purpose: effects.ForTargets(game.TargetPurpose{Slot: 0, UntilEndOfTurn: game.TargetHarm}),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := ctx.ClauseTarget(0)
				if !ok {
					return nil
				}
				x := len(ctx.Exiled())
				return effects.BoostUntilEOT{Target: t.ID, Power: -x, Toughness: -x, Label: "Painbringer — -X/-X"}.Apply(ctx)
			},
		}},
	})
}
