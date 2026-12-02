package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Skirk Alarmist — Creature — Human Wizard {1}{R}, 1/2 (Legions, S82 OLD gap batch
// d036, #5609):
//
//	"Haste
//	 {T}: Turn target face-down creature you control face up. At the beginning of
//	 the next end step, sacrifice it."
//
// Turning it up is an effect (CR 701.40b), not the morph special action: it costs
// nothing and "when this is turned face up" triggers fire. The sacrifice is
// scheduled for the next end step either way and names the one object (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a7d20fb0-005b-4bcc-9592-cdbd3fbdd43a",
		Name:            "Skirk Alarmist",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Turn target face-down creature you control face up. At the beginning of the next end step, sacrifice it.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target face-down creature you control", effects.YouControl(), effects.FaceDown()),
			Effect:  effects.OldD036TurnFaceUpThenSacrificeAtEnd,
		}},
	})
}
