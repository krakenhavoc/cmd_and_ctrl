package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Steamflogger Temp — Creature — Goblin Rigger {1}{R}, 2/1 (Unstable, S82
// GAP7 f149, #6479):
//
//	"{6}, {T}: This creature assembles a Contraption. (Put the top card of
//	 your Contraption deck face up onto one of your sprockets.)"
//
// The creature is the one assembling, so as a Rigger each Steamflogger Boss
// you control doubles it (Assemble.ByThis).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "92e34cfd-d27a-4352-9451-95ddfa3976dd",
		Name:         "Steamflogger Temp",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{6}, {T}: This creature assembles a Contraption.",
			Cost:    effects.Plus(effects.ManaCost("{6}"), effects.TapCost()),
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect:  effects.Do(effects.Assemble{N: 1, ByThis: true}),
		}},
	})
}
