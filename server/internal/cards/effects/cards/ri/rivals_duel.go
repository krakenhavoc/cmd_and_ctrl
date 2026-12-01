package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rivals' Duel — Sorcery {3}{R} (Planechase 2012, S82 OLD gap batch c018,
// #5569):
//
//	"Choose two target creatures that share no creature types. Those
//	 creatures fight each other."
//
// Two target clauses, the second related to the first by SharesNoCreatureType
// (a new TargetRelation kind, the complement of "share a creature type"): the
// pair is judged as the spell is cast (CR 601.2c) and again as it resolves
// (CR 608.2b), on creature types after the layers, so a changeling shares a
// type with every creature that has one. Both are creatures of any player, and
// they must be different objects. The fight is Mutant's Prey's, and happens
// only while both are still legal targets (CR 701.14b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4ade4e30-4008-4931-b88e-605776a96b58",
		Name:         "Rivals' Duel",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets: effects.Clauses(
			effects.TargetCreature("target creature"),
			effects.Distinct(effects.SharesNoCreatureTypeWithTarget(
				effects.TargetCreature("another target creature that shares no creature types with it"), 0)),
		),
		OnResolve: effects.ResolveSteps(effects.Instruction(effects.FightTargetClauses)),
	})
}
