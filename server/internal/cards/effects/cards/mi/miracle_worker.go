package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Miracle Worker — Creature — Human Cleric {W}, 1/1 (The Dark, S82 OLD b862,
// #5638):
//
//	"{T}: Destroy target Aura attached to a creature you control."
//
// The target is an Aura on the battlefield whose host is a creature the
// activator controls, read when the ability is announced and again as it
// resolves (CR 608.2b): an Aura that moved to someone else's creature, or
// left, is not destroyed. The Aura's own controller does not matter.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "86ddbc56-3318-49cf-be95-78772ef87637",
		Name:         "Miracle Worker",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Destroy target Aura attached to a creature you control.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true},
			Cost:    effects.TapCost(),
			Targets: effects.TargetPermanent("target Aura attached to a creature you control",
				effects.S82OldB862AuraAttachedTo(func(caster uuid.UUID, h game.Card) bool { return h.IsCreature() && h.Controller == caster })),
			Effect: effects.S82OldB862DestroyTheTarget,
		}},
	})
}
