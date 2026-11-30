package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Scarwood Hag — Creature — Hag {1}{G}, 1/1 (The Dark, S82 OLD b858, #5638):
//
//	"{G}{G}{G}{G}, {T}: Target creature gains forestwalk until end of turn.
//	 {T}: Target creature loses forestwalk until end of turn."
//
// Both rows tap, so summoning sickness applies (CR 302.6). The grant is a layer-6 keyword until end of
// turn; the loss is a layer-6 removal with its own timestamp (CR 613.1f), so a grant made after it
// puts forestwalk back and one made before does not.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2b483041-4dea-468a-9857-50dae2e8a57d",
		Name:         "Scarwood Hag",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}{G}{G}{G}, {T}: Target creature gains forestwalk until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "forestwalk")),
			Cost:    effects.Plus(effects.ManaCost("{G}{G}{G}{G}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.NeoB07TargetGetsUntilEOT("Scarwood Hag — forestwalk until end of turn", 0, 0, "forestwalk"),
		}, {
			Label:   "{T}: Target creature loses forestwalk until end of turn.",
			Purpose: effects.WithAnswers(effects.ForTargets(effects.HarmUntilEOT(0, 0, 0)), game.AnswerRestrict),
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				return effects.UntilEndOfTurn(ctx, id, nil, "Scarwood Hag — loses forestwalk until end of turn", game.RemoveKeywordsMod("forestwalk"))
			},
		}},
	})
}
