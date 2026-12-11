package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chic // Ago — split card, oracle 23d8a960-e911-480b-84ae-62e6919ef513
// (Unknown Event, S82 gap7 f164, #6479):
//
//	Chic {1}{U} — Instant: "Put a +1/+1 counter on target creature. It gains
//	  hexproof until end of turn. If it's sophisticated, draw a card. (A creature
//	  is sophisticated if its name contains fifteen or more letters.)
//	  Fuse (You may cast one or both halves of this card from your hand.)"
//	Ago {3}{U} — Instant: "Put target creature on top of its owner's library.
//	  Fuse (You may cast one or both halves of this card from your hand.)"
//
// Both halves are ADR 0034 faces (Chic under the bare oracle ID, Ago under
// "#1"); the fused cast is the engine's (CR 702.102). Sophisticated is read off
// the creature's name as it is after the counter lands (CR 201.2), counting
// letters only: punctuation and spaces are not letters. The spell's own hexproof
// grant does not make its target illegal (CR 115.7: it is already chosen).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "23d8a960-e911-480b-84ae-62e6919ef513",
		Name:         "Chic",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "hexproof")), game.AnswerProtect|game.AnswerPump),
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			if err := (effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
				return err
			}
			if err := (effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"hexproof"}, Label: "Chic — hexproof"}).Apply(ctx); err != nil {
				return err
			}
			c, ok := ctx.Game.LookupCardForEffect(id)
			if !ok || effects.LettersInNameCount(c.Effective().Name) < 15 {
				return nil
			}
			return effects.DrawCards{N: 1}.Apply(ctx)
		},
	})
	effects.Register(effects.Spec{
		OracleID:     "23d8a960-e911-480b-84ae-62e6919ef513#1",
		Name:         "Ago",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve:    effects.PutTargetOnTopOfOwnersLibrary,
	})
}
