package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Radiate — Instant {3}{R}{R} (Secret Lair Drop):
//
//	"Choose target instant or sorcery spell that targets only a single permanent or
//	 player. Copy that spell for each other permanent or player the spell could target.
//	 Each copy targets a different one of those permanents and players."
//
// Mirrorwing Dragon's copy of a spell for each other object it could target instead
// (SpellCouldTargetInsteadForEffect, CopySpellRetargetedEachForEffect: ONE copy
// instruction, CR 707.10e), widened from "creatures its controller controls" to every
// permanent on the battlefield and every player still in the game. The copies are
// controlled by Radiate's controller, so each target is judged for them (CR 115.7b is
// not asked: the copies' targets are set, not chosen), and one the spell could not
// target (a hexproof creature the controller can't target, an illegal clause) gets no
// copy. The spell must target a single permanent or player on the battlefield or at
// the table, as it does when Radiate is cast and again as it resolves (CR 608.2b); a
// spell that has left the stack makes Radiate do nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2e5163bd-9b8a-4d1e-9ba9-8666c7348dfd",
		Name:         "Radiate",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets: effects.TargetSpell("target instant or sorcery spell that targets only a single permanent or player",
			effects.Or(effects.Instant(), effects.Sorcery()), effects.OldC004TargetsOnlyASinglePermanentOrPlayer),
		OnResolve: effects.OldC004RadiateResolves,
	})
}
