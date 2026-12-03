package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Weave the Nightmare — Instant {1}{U}{B} (Alchemy: Outlaws of Thunder
// Junction):
//
//	"Choose one. If you control a nonland permanent you don't own as you
//	 cast this spell, you may choose two instead.
//	 • Heist target opponent's library.
//	 • Target creature gets -5/-5 until end of turn.
//	 • Counter target noncreature spell."
//
// The mode count is OrUpToIf with a condition read at announce (CR
// 601.2b). The heist bullet is heist.go's (S7-05); the bullets run in
// printed order (CR 608.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bd581eb6-1a12-4985-9a41-65c5c322d849",
		Name:         "Weave the Nightmare",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeSteps("Heist target opponent's library.", effects.HeistTargetOpponent(), effects.Heist{}),
			effects.ModeWithPurpose(effects.ModeDoing("Target creature gets -5/-5 until end of turn.", effects.TargetCreature("target creature"),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok || t.Kind != game.TargetCard {
						return nil
					}
					return effects.BoostUntilEOT{Target: t.ID, Power: -5, Toughness: -5, Label: "Weave the Nightmare — -5/-5 until end of turn"}.Apply(ctx)
				}), game.Purpose{Answers: game.AnswerRemove}),
			effects.ModeDoing("Counter target noncreature spell.", effects.TargetSpell("target noncreature spell", effects.Noncreature()), effects.CounterTheModesTarget),
		).OrUpToIf(2, effects.YouControlANonlandPermanentYouDontOwn),
	})
}
