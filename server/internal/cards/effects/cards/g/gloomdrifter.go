package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gloomdrifter — Creature — Zombie Minion {3}{B}, 2/2 (Torment, S82 gap d003,
// #5612):
//
//	"Flying
//	 Threshold — As long as there are seven or more cards in your graveyard, this
//	 creature has 'When this creature enters, nonblack creatures get -2/-2 until
//	 end of turn.'"
//
// The enters ability exists only if the graveyard held seven cards as the
// creature entered (ThresholdEntersTrigger); once triggered it resolves whatever
// the graveyard holds then. Biting Rain's -2/-2 over the nonblack creatures
// there are as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "cfc1156c-b787-4212-96e0-a8e3609069b7",
		Name:            "Gloomdrifter",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Purpose:         game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepMinus, Amount: 2}},
		Triggered: []game.TriggeredAbility{
			effects.ThresholdEntersTrigger("Gloomdrifter — nonblack creatures get -2/-2 until end of turn",
				effects.Do(effects.BoostUntilEOT{Match: effects.And(effects.Creature(), effects.NonBlack()), Power: -2, Toughness: -2,
					Label: "Gloomdrifter — nonblack creatures get -2/-2 until end of turn"})),
		},
	})
}
