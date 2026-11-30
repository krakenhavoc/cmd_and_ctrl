package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Radjan Spirit — Creature — Spirit {3}{G}, 3/2 (Legends, S82 OLD b866, #5639):
//
//	"{T}: Target creature loses flying until end of turn."
//
// A layer 6 ability-removing effect with its own timestamp (CR 613.1f), so a
// flying granted later in the turn puts it back. The target is chosen on
// activation and re-checked at resolution. A tap ability, so summoning
// sickness applies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c9ffce6c-a113-4c9d-9148-5ace68f68793",
		Name:         "Radjan Spirit",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Target creature loses flying until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				return effects.UntilEndOfTurn(ctx, id, nil, "Radjan Spirit — loses flying", game.RemoveKeywordsMod("flying"))
			},
		}},
	})
}
