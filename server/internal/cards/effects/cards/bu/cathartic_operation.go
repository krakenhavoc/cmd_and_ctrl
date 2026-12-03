package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cathartic Operation — Instant {3}{U}{B} (Alchemy: Tarkir: Dragonstorm,
// S82 GAP7 batch f110, #6479):
//
//	"Return up to two target creature cards from your graveyard to your
//	 hand, then seek two noncreature, nonland cards."
//
// The targets are checked as it resolves (CR 608.2b); with none left the
// returns do nothing but the seek still happens (it is not tied to the
// targets). The seek (seek.go, seam S7-03) takes two different noncreature,
// nonland cards at random.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "246e1349-2036-4325-b22d-be8d93d72658",
		Name:         "Cathartic Operation",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue, Tutors: 2},
		Targets:      effects.TargetCardInGraveyard("up to two target creature cards from your graveyard", effects.YouOwn(), effects.Creature()).WithCount(0, 2),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error { return effects.ReturnLegalGraveyardTargetsToHand(ctx) }),
			effects.Seek{N: 2, Match: func(c game.Card) bool { return !c.IsCreature() && !c.IsLand() }},
		),
	})
}
