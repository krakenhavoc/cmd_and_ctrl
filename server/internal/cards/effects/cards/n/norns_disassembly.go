package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Norn's Disassembly — Enchantment {W} (Alchemy: The Brothers' War, S82
// GAP7 batch f106, #6479):
//
//	"{1}{W}, Sacrifice a historic permanent: Seek a historic card."
//
// A historic permanent is an artifact, a legendary permanent or a Saga (CR
// 700.6), read through the layered view when it is chosen for the cost. The
// seek (seek.go, seam S7-03) is read on the card in the library, where a
// historic card is an artifact card, a legendary card or a Saga card.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "404d8766-28bc-427b-99a7-eb74c8d8bf18",
		Name:         "Norn's Disassembly",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{W}, Sacrifice a historic permanent: Seek a historic card.",
			Purpose: game.Purpose{Tutors: 1, Answers: game.AnswerSacOutlet | game.AnswerProtect | game.AnswerSurvive},
			Cost:    effects.Plus(effects.ManaCost("{1}{W}"), effects.SacrificeN(1, "a historic permanent", effects.B14Historic())),
			Effect:  effects.Do(effects.Seek{N: 1, Match: effects.B09IsHistoric}),
		}},
	})
}
