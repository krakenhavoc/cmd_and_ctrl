package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grave Expectations — Instant {B} (Alchemy: Outlaws of Thunder Junction):
//
//	"Choose one —
//	 • Heist target opponent's library.
//	 • Exile up to three target cards from your opponents' graveyards. You
//	   gain 3 life."
//
// The first bullet is the heist (heist.go, S7-05). The second exiles each
// still-legal target, then gains the life, which happens with no target
// chosen ("up to").
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8f39065f-0b29-43ec-94bd-73027ce7f0cb",
		Name:         "Grave Expectations",
		Purpose:      game.Purpose{Answers: game.AnswerGraveyard},
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeSteps("Heist target opponent's library.", effects.HeistTargetOpponent(), effects.Heist{}),
			effects.ModeSteps("Exile up to three target cards from your opponents' graveyards. You gain 3 life.",
				effects.TargetCardInGraveyard("up to three target cards from your opponents' graveyards", effects.Not(effects.YouOwn())).WithCount(0, 3),
				effects.Instruction(func(ctx *effects.Context) error {
					for _, t := range ctx.ModeTargets(ctx.Occurrence()) {
						if t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
							continue
						}
						if err := (effects.ExileTarget{Target: t.ID}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
				effects.GainLife{Amount: 3}),
		),
	})
}
