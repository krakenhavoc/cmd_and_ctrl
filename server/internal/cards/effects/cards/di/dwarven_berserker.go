package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dwarven Berserker — Creature — Dwarf Berserker {1}{R}, 1/1 (Weatherlight, S82 older sets batch 778, #5629):
//
//	"Whenever this creature becomes blocked, it gets +3/+0 and gains trample until end of turn."
//
// Fires once as the creature becomes blocked (CR 509.3d), however many creatures block it. The pump and
// the keyword are granted to the creature as it is now, if it is still the same object (CR 400.7): each
// step refuses a source that left and came back. As a Do of two described steps it declares its
// footprint, so it doesn't ask for an order beside another described block trigger (#8693).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cc43507a-ca61-45ae-ac0a-4ddb851c27ef",
		Name:         "Dwarven Berserker",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBecomesBlocked, effects.ThisBecomesBlocked,
				"Dwarven Berserker — it gets +3/+0 and gains trample until end of turn",
				effects.Do(
					effects.ThisGetsUntilEOT{Power: 3, Label: "Dwarven Berserker — +3/+0"},
					effects.ThisKeywordsUntilEOT{Keywords: []string{"trample"}, Label: "Dwarven Berserker — trample"},
				)),
		},
	})
}
