package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sarpadian Empires, Vol. VII — Artifact — Book {3} (Time Spiral, #5596):
//
//	"As this artifact enters, choose white Citizen, blue Camarid, black Thrull,
//	 red Goblin, or green Saproling.
//	 {3}, {T}: Create a 1/1 creature token of the chosen color and type."
//
// An as-enters choice among five anchor phrases (ChooseOptionAsEnters, written
// onto the permanent, CR 614.12), each naming one printed 1/1 token. The
// activation reads the choice as the ability resolves, as the artifact last
// existed if it has left (CR 608.2h). Before an answer arrives it makes
// nothing. An artifact has no summoning sickness (CR 302.6 is for creatures),
// so it can be activated the turn it enters.
//
// No simplification.
func init() {
	options := make([]string, 0, len(effects.SarpadianEmpiresTokens))
	for _, t := range effects.SarpadianEmpiresTokens {
		options = append(options, t.Option)
	}
	effects.Register(effects.Spec{
		OracleID:     "f71d55f5-f220-4cb0-9468-b8d339ab8535",
		Name:         "Sarpadian Empires, Vol. VII",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseOptionAsEnters("Sarpadian Empires, Vol. VII", options...),
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, {T}: Create a 1/1 creature token of the chosen color and type.",
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
			Effect:  effects.SarpadianEmpiresMakeToken,
		}},
	})
}
