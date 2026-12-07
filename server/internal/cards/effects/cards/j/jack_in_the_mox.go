package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jack-in-the-Mox — Artifact {0} (Unhinged, S82 GAP8 g016, #6479):
//
//	"{T}: Roll a six-sided die. This ability has the indicated effect.
//	 1 — Sacrifice this artifact and you lose 5 life.
//	 2 — Add {W}.
//	 3 — Add {U}.
//	 4 — Add {B}.
//	 5 — Add {R}.
//	 6 — Add {G}."
//
// A mana ability (CR 605.1a) whose output is decided by a die (S8-06,
// game.ManaRandom). It may be activated mid-payment (CR 605.3a), so the die
// is rolled settled: a replacement of the roll still applies, and nothing
// waits on a question. The auto-tapper never plans it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "86c3c5b5-fdc0-4562-ba7b-be84f6b027b6",
		Name:         "Jack-in-the-Mox",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:  effects.ManaAbilityCost{Tap: true},
			Label: "{T}: Roll a six-sided die. 1 — Sacrifice this artifact and you lose 5 life. 2 — Add {W}. 3 — Add {U}. 4 — Add {B}. 5 — Add {R}. 6 — Add {G}.",
			Random: &game.ManaRandom{DieSides: 6, Faces: []game.ManaRandomFace{
				{SacrificeSelf: true, LoseLife: 5},
				{Produced: "{W}"},
				{Produced: "{U}"},
				{Produced: "{B}"},
				{Produced: "{R}"},
				{Produced: "{G}"},
			}},
		}},
	})
}
