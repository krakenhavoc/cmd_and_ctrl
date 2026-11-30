package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Emissary's Ploy — Conspiracy (Conspiracy: Take the Crown, #5540):
//
//	"(Start the game with this conspiracy face up in the command zone.)
//	 Before drawing your opening hand, choose 1, 2, or 3.
//	 You may spend mana as though it were mana of any color to cast creature
//	 spells with mana value equal to the chosen number."
//
// The number is chosen as the conspiracy goes into the command zone, and the
// deal waits for it as it waits for a hidden agenda's name (ADR 0227's
// 2026-11-30 amendment): an option pick whose answer is the card's
// ChosenNumber. The spend grant is Unexpected Potential's shape (CR 609.4b),
// read from the command zone (CR 315.5), for creature spells whose mana value
// is that number.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "88e936c3-cab9-430f-baa1-930ff557cbf6",
		Name:          "Emissary's Ploy",
		Completeness:  effects.CompletenessFull,
		Pregame:       &game.ConspiracyPregame{ChooseNumber: []int{1, 2, 3}},
		AnyColorSpend: effects.YouMaySpendManaAsAnyColorToCastCreatureSpellsWithTheChosenManaValue(),
	})
}
