package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Battlegate Mimic — Creature — Shapeshifter {1}{R/W} 2/1 (Eventide, #5590):
//
//	"Whenever you cast a spell that's both red and white, this creature has
//	 base power and toughness 4/2 until end of turn and gains first strike
//	 until end of turn."
//
// One trigger (S82OldB526Mimic, shared by the cycle): the spell's colours
// are read as it was cast, a spell of one of the colours alone does nothing,
// and the base P/T is a layer 7b change that counters and later pumps still
// add to.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0af189d3-4de1-483e-aac4-dd5d51a57d9c",
		Name:         "Battlegate Mimic",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.S82OldB526Mimic("Battlegate Mimic", "R", "W", 4, 2, false, "first strike"),
		},
	})
}
