package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wirewood Pride — Instant {G} (Onslaught, #5610):
//
//	"Target creature gets +X/+X until end of turn, where X is the number of
//	 Elves on the battlefield."
//
// A Giant Growth whose X is counted once as the spell resolves, over every
// player's Elves (a changeling counts, CR 702.73a), the target included if it
// is one. A target that is no longer legal fizzles (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ff19f10c-777c-4688-b1ab-99e53afaf629",
		Name:         "Wirewood Pride",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0)), game.AnswerPump),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			x := len(effects.MatchingBattlefield(ctx, effects.HasSubtype("Elf")))
			return effects.BoostUntilEOT{Target: id, Power: x, Toughness: x, Label: "Wirewood Pride — +X/+X"}.Apply(ctx)
		},
	})
}
