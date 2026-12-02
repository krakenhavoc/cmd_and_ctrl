package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gempalm Strider — Creature — Elf {1}{G}, 2/2 (Legions, S82 OLD gap batch d033,
// #5609):
//
//	"Cycling {2}{G}{G} ({2}{G}{G}, Discard this card: Draw a card.)
//	 When you cycle this card, Elf creatures get +2/+2 until end of turn."
//
// The cycle trigger fires from the graveyard (CR 702.29c) and pumps every Elf
// creature on the battlefield, any player's, as it resolves (CR 611.2c).
//
// No simplification.
func init() {
	const label = "Gempalm Strider — cycled: Elf creatures get +2/+2 until end of turn"
	effects.Register(effects.Spec{
		OracleID:     "48792146-e20c-4d93-83af-f746069fc6f1",
		Name:         "Gempalm Strider",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Cycling("{2}{G}{G}")},
		Triggered: []game.TriggeredAbility{
			effects.InGraveyard(effects.On(game.EventCycle, effects.Self, label,
				effects.Do(effects.BoostUntilEOT{Match: effects.OfCreatureType("Elf"), Power: 2, Toughness: 2, Label: label}))),
		},
	})
}
