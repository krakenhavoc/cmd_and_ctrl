package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// There // They're // Their — a split card with THREE halves, each an
// Instant — Lesson (Mystery Booster 2 playtest card, S82 #5465):
//
//	There {U}: Exile target creature you control, then return it to the
//	battlefield under its owner's control.
//	They're {1}{U}: Up to three target creatures can't be blocked this
//	turn.
//	Their {2}{U}: Target opponent gains control of target creature you
//	control.
//
// The split rules are read over three halves (game.IsSplitCard): the
// player chooses one half to cast (CR 709.3), and in every other zone the
// card has all three halves' characteristics (CR 709.4: three names, mana
// value 6, blue). Each half registers under its face's catalog key,
// "<oracle>", "<oracle>#1" and "<oracle>#2", as a two-halved card's do.
func init() {
	const oracle = "a865ed92-d1aa-416a-b8cd-d4cef11b0fef"
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "There",
		Purpose:      game.Purpose{Answers: game.AnswerSurvive, Targets: game.ForTargets(effects.FlickersTarget(0))},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature you control", effects.YouControl()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.FlickerFirstLegalTargetUnderOwner(ctx.Game, item)
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#1",
		Name:         "They're",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithEmptyWithoutTargets(effects.WithAnswers(effects.ForTargets(effects.CantBeBlockedUntilEOT(0, 0, 0)), game.AnswerCombatGrant)),
		Targets:      effects.TargetCreature("up to three target creatures").WithCount(0, 3),
		OnResolve:    effects.TargetsCantBeBlockedThisTurn("They're — can't be blocked this turn"),
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#2",
		Name:         "Their",
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Completeness: effects.CompletenessFull,
		Targets: effects.Clauses(
			effects.TargetPlayer("target opponent", effects.Opponent()),
			effects.TargetCreature("target creature you control", effects.YouControl()),
		),
		OnResolve: effects.TargetOpponentGainsControlOfTargetCreature("Their — target opponent gains control of it"),
	})
}
