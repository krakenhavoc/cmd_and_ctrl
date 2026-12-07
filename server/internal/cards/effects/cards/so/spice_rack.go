package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spice Rack — Artifact {2} (Unknown Event playtest, S82 GAP8 batch g029,
// seam S8-15, #6479):
//
//	"As Spice Rack enters the battlefield, choose an opponent.
//	 The chosen player's maximum Commander size is one. (They can only
//	 have one commander in their command zone. If they ever have more
//	 than one, they must put any excess commanders into their graveyard.)
//	 Cycling {2}"
//
// While Spice Rack is on the battlefield with its abilities, the chosen
// opponent's command zone holds at most one commander
// (Spec.ChosenPlayerCommanderLimit, game/commander_followups.go): with one
// there already, neither CR 903.9a nor CR 903.9b offers them the command
// zone for another, so it stays where it went; with more than one there
// (two partners), they choose the one that stays, as a state-based check,
// and put the rest into their graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                   "ee86a65f-047d-44cc-b78e-3aa932f6cb7d",
		Name:                       "Spice Rack",
		Completeness:               effects.CompletenessFull,
		AsEnters:                   effects.ChoosePlayerAsEnters("Spice Rack", effects.Opponents),
		ChosenPlayerCommanderLimit: 1,
		Activated:                  []effects.ActivatedAbility{effects.Cycling("{2}")},
	})
}
