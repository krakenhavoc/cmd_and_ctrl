package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pyromancy 101 — Sorcery — Lesson {R} (Mystery Booster 2 playtest):
//
//	"Pyromancy 101 deals 1 damage to any target.
//	 Teach {1}{R} (Then exile this spell taught to a creature you control.
//	 For as long as this card remains exiled, that creature has "{T}: Copy
//	 the exiled card. You may cast the copy for its teach cost.")"
//
// One damage to any target, then teach (game/teach.go): the card is exiled
// taught to a creature its controller controls (asked when there are
// several; to the graveyard as usual when there is none). The taught
// creature's "{T}: Copy the exiled card" offers the copy for {1}{R} in
// place of its mana cost; the copy deals its damage and, being no card,
// ceases to exist as it leaves the stack (CR 707.10a) instead of being
// taught.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "05cae189-f0c5-403b-9216-262ff186c92d",
		Name:         "Pyromancy 101",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		TeachCost:    "{1}{R}",
		Purpose:      game.Purpose{Targets: game.ForTargets(effects.DamageToTarget(0, 1)), Answers: game.AnswerRemove},
		OnResolve:    effects.DealOneDamageToTheTarget,
	})
}
