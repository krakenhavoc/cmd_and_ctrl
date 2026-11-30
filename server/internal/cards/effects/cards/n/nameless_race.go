package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nameless Race — Creature {3}{B}, */* (The Dark, S82 OLD b862, #5638):
//
//	"Trample
//	 As this creature enters, pay any amount of life. The amount you pay can't
//	 be more than the total number of white nontoken permanents your opponents
//	 control plus the total number of white cards in their graveyards.
//	 Nameless Race's power and toughness are each equal to the life paid as it
//	 entered."
//
// Minion of the Wastes's as-enters payment (PayAnyAmountOfLifeAsEnters) with
// the printed ceiling: the smaller of that count, read as it enters, and the
// controller's life total (CR 119.4; ChooseNumber.CapLife). Nobody is asked
// when the ceiling is 0 or their life can't change (CR 119.8). The number is
// stored on the permanent (Card.ChosenNumber) and read by a layer 7a
// characteristic-defining ability (CR 604.3), so a Race that paid nothing is
// 0/0 and dies to state-based actions (CR 704.5f). It is a creature with no
// creature type, as printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "35a717ea-bd32-4714-b402-de7f15398e52",
		Name:            "Nameless Race",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		AsEnters:        effects.S82OldB862PayUpToAsEnters("Nameless Race", effects.S82OldB862NamelessRaceCap),
		Static: []game.StaticAbility{
			effects.S82OldB769LifePaidPT("Nameless Race's power and toughness are each equal to the life paid as it entered."),
		},
	})
}
