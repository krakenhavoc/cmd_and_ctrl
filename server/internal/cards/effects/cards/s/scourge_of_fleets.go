package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Scourge of Fleets — Creature — Kraken {5}{U}{U} 6/6 (Commander Legends, S82 older-set gap c006, #5507):
//
//	"When this creature enters, return each creature your opponents control with
//	 toughness X or less to its owner's hand, where X is the number of Islands you
//	 control."
//
// X is counted as the ability resolves (an Island is a land with the Island
// subtype, so a nonbasic Island counts, read through the layers). Every
// creature an opponent controls with toughness X or less returns in one
// simultaneous event (BounceAllMatching); tokens cease to exist. The step
// declares its footprint (BounceOpponentsCreaturesByIslands, #8616), so a
// token copy's entry is read by the trigger-order check.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "57308fc8-8915-4211-a5fd-9363caea9ab9",
		Name:         "Scourge of Fleets",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepBounce, OpponentsOnly: true, Partial: true}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Scourge of Fleets — return each creature your opponents control with toughness X or less to its owner's hand",
				effects.Do(effects.BounceOpponentsCreaturesByIslands{})),
		},
	})
}
