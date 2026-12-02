package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Grinning Demon — Creature — Demon {2}{B}{B}, 6/6 (Onslaught):
//
//	"At the beginning of your upkeep, you lose 2 life.
//	 Morph {2}{B}{B}"
//
// Benthic Djinn's upkeep loss. Face down it is a 2/2 with no text, so it
// costs no life (CR 708.2a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "3db0207d-d80b-4915-b157-6a3e5b3a154e",
		Name:             "Grinning Demon",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{B}{B}")},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Grinning Demon — you lose 2 life", effects.Do(effects.GainLife{Amount: -2})),
		},
	})
}
