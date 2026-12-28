package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Battlefield Promotion — Instant {1}{W} (Jumpstart Selesnya deck
// request, #4893):
//
//	"Put a +1/+1 counter on target creature. That creature gains first
//	 strike until end of turn. You gain 2 life."
//
// The counter, then first strike until end of turn, on the target if it is
// still legal; then the life. With its only target illegal the spell does
// not resolve at all (CR 608.2b), so no life is gained.
//
// No simplification.
func init() {
	steps := append(effects.PlusOneCounterThenKeywordOnTheTarget("first strike", "Battlefield Promotion — first strike until end of turn"),
		effects.GainLife{Amount: 2})
	effects.Register(effects.Spec{
		OracleID:     "303d74d0-84db-4694-bb1a-470cf470bc4f",
		Name:         "Battlefield Promotion",
		Purpose:      game.Purpose{Answers: game.AnswerPump | game.AnswerCombatGrant}, // #4734 slice 6
		Completeness: effects.CompletenessFull,
		Targets:      effects.Beneficial(effects.TargetCreature("target creature")),
		OnResolve:    effects.ResolveSteps(steps...),
	})
}
