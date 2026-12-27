package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Avoid Fate — Instant {G} (Legends, S82 OLD batch 883, #5639):
//
//	"Counter target instant or Aura spell that targets a permanent you control."
//
// The target is an instant or an Aura spell with a target that is a permanent
// the caster controls, read when the spell is cast and again as Avoid Fate
// resolves (CR 608.2b); an illegal target makes it fizzle.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c04dd88f-fb7f-43be-b586-7fc5642073dc",
		Name:         "Avoid Fate",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetSpell("target instant or Aura spell that targets a permanent you control", effects.OldB883InstantOrAuraSpellTargetingYourPermanent()),
		OnResolve:    effects.OldB883CounterTheTargetSpell,
	})
}
