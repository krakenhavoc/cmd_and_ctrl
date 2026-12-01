package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Havoc Demon — Creature — Demon {5}{B}{B}, 5/5 (Eternal Masters, S82 gap
// batch c010, #5542):
//
//	"Flying
//	 When this creature dies, all creatures get -5/-5 until end of turn."
//
// The creatures are those on the battlefield as the trigger resolves, locked
// then (CR 611.2c): one that enters later is not shrunk. The Demon is already
// in the graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "246d7f6b-7ffa-46dc-b5cb-6959f47a7dc3",
		Name:            "Havoc Demon",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(
				effects.WhenThisDies("Havoc Demon — all creatures get -5/-5 until end of turn", effects.Do(effects.BoostUntilEOT{Match: effects.Creature(), Power: -5, Toughness: -5, Label: "Havoc Demon — -5/-5"})),
				game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepMinus, Amount: 5}}),
		},
	})
}
