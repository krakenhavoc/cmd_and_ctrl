package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Trial // Error — split card, oracle a40bebe3-6f00-4754-9f70-351055e3b524
// (Commander 2016, S82 gap batch c010, #5537):
//
//	Trial — Instant {W}{U}: "Return all creatures blocking or blocked by
//	        target creature to their owner's hand."
//	Error — Instant {U}{B}: "Counter target multicolored spell."
//
// Both halves register as ADR 0034 faces (Wear // Tear's shape): Trial under
// the bare oracle ID, Error under "#1". Trial's creatures are the ones
// blocking the target attacker or blocked by the target blocker, read as it
// resolves (CR 608.2h); the target itself stays.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a40bebe3-6f00-4754-9f70-351055e3b524",
		Name:         "Trial",
		Purpose:      game.Purpose{HitsUntargetedPermanents: true},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve:    effects.TrialBounceBlockersAndBlocked,
	})
	effects.Register(effects.Spec{
		OracleID:     "a40bebe3-6f00-4754-9f70-351055e3b524#1",
		Name:         "Error",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetSpell("target multicolored spell", effects.Multicolored()),
		OnResolve:    effects.CounterTheTargetSpell,
	})
}
