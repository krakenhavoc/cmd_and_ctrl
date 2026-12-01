package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fire Drake — Creature — Drake {1}{R}{R}, 1/2 (The Dark, S82 OLD b859, #5638):
//
//	"Flying
//	 {R}: This creature gets +1/+0 until end of turn. Activate only once each turn."
//
// The limit counts announcements of this ability by this object (CR 602.1b), so a second try the same
// turn is never offered, even with the first still on the stack; it starts over each turn.
//
// No simplification.
func init() {
	row := effects.ThisGetsRow("{R}", 1, 0, "Fire Drake")
	row.Label = "{R}: This creature gets +1/+0 until end of turn. Activate only once each turn."
	row.Condition = effects.OncePerTurnActivation(row.Label)
	effects.Register(effects.Spec{
		OracleID:        "fd3bcc9b-7d84-478e-aef5-2e44610107c7",
		Name:            "Fire Drake",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated:       []effects.ActivatedAbility{row},
	})
}
