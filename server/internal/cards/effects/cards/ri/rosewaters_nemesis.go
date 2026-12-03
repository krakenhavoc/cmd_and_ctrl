package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rosewater's Nemesis — Creature — Monkey Cleric {3}{W}{W}, 4/6 (Unknown Event,
// S82 gap7 f068, #6479):
//
//	"Vigilance, protection from Phyrexians
//	 Poison Tolerance +3 (It takes three additional poison counters for you to
//	 lose the game to poison.)"
//
// Protection from a creature type (Midnight Duelist's shape) and the declared
// poison tolerance (Burn the Phyresis, Drake with Set's Mechanic).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c21658ae-f570-43e5-82f4-d7f862251553",
		Name:            "Rosewater's Nemesis",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance", "protection from Phyrexians"},
		PoisonTolerance: 3,
	})
}
