package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mirri — Vanguard (Vanguard series, hand +0, life +5):
//
//	"If a basic land you control is tapped for mana, it produces mana of a
//	 color of your choice instead of any other type."
//
// A replacement effect of a vanguard, working from its owner's command zone (CR
// 902.7, ADR 0232): Pulse of Llanowar's (#6210), for the basic lands its owner
// controls. The color is chosen as part of the tap (a mana ability can't
// pause, CR 605.3b), by hand through the five-color pick and by the auto-tapper
// as the cost needs; the amount of mana is unchanged. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e758193b-9162-44d5-a624-74ba6f266af3",
		Name:         "Mirri",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.TappedForManaProducesAColorOfYourChoice(
			"Mirri — if a basic land you control is tapped for mana, it produces mana of a color of your choice instead of any other type.",
			false, effects.BasicLandYouControl)},
	})
}
