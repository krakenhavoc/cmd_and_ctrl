package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hallowed Priest — Creature — Human Cleric {1}{W}, 1/1 (Arena Beta, S82 gap7
// f083, #6479):
//
//	"Whenever you gain life, put a +1/+1 counter on this creature."
//
// Ajani Resolute's trigger: one per life-gain event, with the counter put on
// this object only while it is still the same permanent on the battlefield
// (CounterOnThis).
//
// No simplification.
func init() {
	const label = "Hallowed Priest — put a +1/+1 counter on this creature"
	effects.Register(effects.Spec{
		OracleID:     "01dc15ee-83de-49d5-aa37-e0bdd419887e",
		Name:         "Hallowed Priest",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouGainLife(label, effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}
