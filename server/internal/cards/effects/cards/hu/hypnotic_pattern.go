package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hypnotic Pattern — Instant {U} (Alchemy: Baldur's Gate, S82 GAP7 f114,
// #6479):
//
//	"Target creature perpetually gets -2/-0.
//	 Target creature gets -2/-0 until end of turn."
//
// Two instances of the word "target", so one creature may be both (CR
// 115.3). The first is a perpetual change to the card (S7-04,
// game/perpetual.go): a layer 7c -2/-0 in every zone from now on. The
// second is an ordinary until-end-of-turn -2/-0. Each clause does
// nothing if its own target is no longer legal (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "81754776-63ac-47a7-be94-6cfafcdbc3f4",
		Name:         "Hypnotic Pattern",
		Completeness: effects.CompletenessFull,
		Targets:      effects.Clauses(effects.TargetCreature("target creature"), effects.TargetCreature("target creature")),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.HarmUntilEOT(1, -2, 0)), game.AnswerRemove),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if err := (effects.PerpetuallyModify{Target: 0, Mods: []game.Mod{game.ModifyPTMod(-2, 0)}}).Apply(ctx); err != nil {
				return err
			}
			t, ok := ctx.ClauseTarget(1)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			return effects.BoostUntilEOT{Target: t.ID, Power: -2, Label: "Hypnotic Pattern — -2/-0"}.Apply(ctx)
		},
	})
}
