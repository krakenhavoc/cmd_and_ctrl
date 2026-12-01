package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Saltblast — Sorcery {3}{W}{W} (Duel Decks: Elspeth vs. Tezzeret, S82 OLD gap
// batch c019, #5578):
//
//	"Destroy target nonwhite permanent."
//
// A one-target destroy over any nonwhite permanent, whoever controls it. A
// colorless permanent is nonwhite. The target is judged again as the spell
// resolves (CR 608.2b), so a permanent that became white in response is
// illegal and survives.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a6a9776b-87f4-4a08-8074-d49fbbe417ae",
		Name:         "Saltblast",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPermanent("target nonwhite permanent", effects.Not(effects.OfColor("W"))),
		OnResolve:    effects.DestroyTheTargetPermanent,
	})
}
