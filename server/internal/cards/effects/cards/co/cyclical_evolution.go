package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cyclical Evolution — Sorcery {3}{G}{G} (Future Sight, S82, #5594):
//
//	"Target creature gets +3/+3 until end of turn. Exile Cyclical Evolution
//	 with three time counters on it.
//	 Suspend 3—{2}{G}"
//
// Giant Growth's pump, then the shared "exile this spell with N time counters"
// tail, so the exiled card is suspended (CR 702.62b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "bc8213f9-bef7-4077-a919-4347ec373de7",
		Name:           "Cyclical Evolution",
		Completeness:   effects.CompletenessFull,
		Targets:        effects.TargetCreature("target creature"),
		Purpose:        effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 3, 3)), game.AnswerPump),
		SpecialActions: []game.SpecialAction{effects.Suspend(3, "{2}{G}")},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := effects.BoostTheTargetUntilEOT(3, 3, "Cyclical Evolution — +3/+3")(item, ctx); err != nil {
				return err
			}
			return effects.Cmdr2S40ExileWithTimeCounters(ctx, 3)
		},
	})
}
