package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lonely End — Instant {1}{B} (Alchemy: Aetherdrift, S82 GAP7 f093,
// #6479):
//
//	"Choose one —
//	 • Target creature gets -3/-3 until end of turn.
//	 • Remove three loyalty counters from target planeswalker.
//	 If you weren't the starting player, you gain 3 life."
//
// The life rides after whichever mode ran; each mode has one target, so a
// spell whose target is gone does nothing at all (CR 608.2b).
//
// No simplification.
func init() {
	gain := func(ctx *effects.Context) error {
		return effects.OldF093IfNotStartingPlayer(ctx, func() error { return effects.GainLife{Amount: 3}.Apply(ctx) })
	}
	effects.Register(effects.Spec{
		OracleID:     "2df9d8c4-f884-4a4d-a1e8-d8b1172344e4",
		Name:         "Lonely End",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.ModeDoing("Target creature gets -3/-3 until end of turn.",
				effects.TargetCreature("target creature"),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok || t.Kind != game.TargetCard {
						return nil
					}
					if err := (effects.BoostUntilEOT{Target: t.ID, Power: -3, Toughness: -3, Label: "Lonely End — -3/-3"}).Apply(ctx); err != nil {
						return err
					}
					return gain(ctx)
				}), effects.ForTargets(effects.HarmUntilEOT(0, -3, -3))),
			effects.ModeDoing("Remove three loyalty counters from target planeswalker.",
				effects.TargetPermanent("target planeswalker", effects.Planeswalker()),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok || t.Kind != game.TargetCard {
						return nil
					}
					if err := (effects.AddCounter{Target: t.ID, Kind: game.CounterLoyalty, N: -3}).Apply(ctx); err != nil {
						return err
					}
					return gain(ctx)
				}),
		),
	})
}
