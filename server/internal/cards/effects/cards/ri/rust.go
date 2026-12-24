package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rust — Instant {G} (Legends, S82 OLD batch 883, #5639):
//
//	"Counter target activated ability from an artifact source. (Mana abilities
//	 can't be targeted.)"
//
// Brown Ouphe's counter as a spell: an activated ability on the stack (a spell,
// a triggered ability and a mana ability are no legal target) whose source is
// an artifact, read as the object it is or last was.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "597ca66c-6bb1-4661-8ed9-8236f546e536",
		Name:         "Rust",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetSpellOrAbility("target activated ability from an artifact source", effects.AnActivatedAbilityItem(), effects.OldB607FromAnArtifactSource()),
		OnResolve:    effects.OldB883CounterTheTargetSpell,
	})
}
