package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Blind with Anger — Instant — Arcane {3}{R} (Champions of Kamigawa, S82
// #5603):
//
//	"Untap target nonlegendary creature and gain control of it until end of
//	 turn. That creature gains haste until end of turn."
//
// Word of Seizing's body (untap, gain control until end of turn, haste), on a
// nonlegendary creature target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "97913c3c-eec0-4510-921a-d70c022f7961",
		Name:         "Blind with Anger",
		Purpose:      game.Purpose{Answers: game.AnswerRemove | game.AnswerCombatGrant},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target nonlegendary creature", effects.Not(effects.Legendary())),
		OnResolve:    effects.TspB1UntapGainControlAndHaste("Blind with Anger"),
	})
}
