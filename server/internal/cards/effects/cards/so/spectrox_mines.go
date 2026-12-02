package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spectrox Mines — Plane — Androzani Minor (Doctor Who, #5473):
//
//	"When you planeswalk to Spectrox Mines and at the beginning of your upkeep,
//	 you lose 3 life and create a Treasure token.
//	 Whenever chaos ensues, create a Food token and a 2/2 black Human Rogue
//	 creature token."
//
// One ability for the planeswalk and the upkeep (Antarctic Research Base's
// shape); the life loss and the Treasure are two instructions of one effect.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4f387b4c-3e4a-419d-9dbe-95c5f797747e",
		Name:         "Spectrox Mines",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Spectrox Mines — you lose 3 life and create a Treasure token",
				effects.Do(effects.GainLife{Amount: -3}, effects.CreateToken{Template: effects.TreasureToken(), N: 1})),
			effects.WheneverChaosEnsues("Spectrox Mines — create a Food token and a 2/2 black Human Rogue creature token",
				effects.Do(effects.CreateToken{Template: effects.FoodToken(), N: 1}, effects.CreateToken{Template: effects.TokenCard("2/2 black Human Rogue"), N: 1})),
		},
	})
}
