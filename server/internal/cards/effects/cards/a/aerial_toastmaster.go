package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aerial Toastmaster — Artifact Creature — Cyborg Rigger {3}{W}, 3/2
// (Unstable, S82 GAP7 f144, #6479):
//
//	"Flying
//	 {3}{W}, Sacrifice another artifact: This creature assembles a
//	 Contraption."
//
// The creature is the one assembling, so as a Rigger each Steamflogger
// Boss you control doubles it (Assemble.ByThis), read as the creature is,
// or last was, on the battlefield (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0812efc4-ae7b-474c-b385-55b5b73a811e",
		Name:            "Aerial Toastmaster",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{W}, Sacrifice another artifact: This creature assembles a Contraption.",
			Cost:    effects.Plus(effects.ManaCost("{3}{W}"), effects.SacrificeAnotherN(1, "another artifact", effects.Artifact())),
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect:  effects.Do(effects.Assemble{N: 1, ByThis: true}),
		}},
	})
}
