package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Seer of the Bright Side — {1}{B} Creature — Human Assassin 4/4 (Unknown
// Event, S82 gap7 f069, #6479):
//
//	"This creature enters with two cage counters on it.
//	 This creature can't attack or block as long as it has a cage counter on it.
//	 At the beginning of your upkeep, remove a cage counter from this creature.
//	 When the last cage counter is removed this way, destroy target creature an
//	 opponent controls."
//
// An entry replacement for the counters (CR 614.1c), a layer-6 self
// restriction read off the counters, and an upkeep trigger whose removal
// creates the CR 603.12 reflexive destroy.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d7bfea15-ced2-415e-b175-4588186536b4",
		Name:         "Seer of the Bright Side",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.B10EntersWithCounters(effects.CageCounter, 2, "Seer of the Bright Side enters with two cage counters on it")},
		Static: []game.StaticAbility{effects.RestrictSelfWhileItHasCounter(effects.CageCounter, game.CantAttack|game.CantBlock,
			"This creature can't attack or block as long as it has a cage counter on it.")},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Seer of the Bright Side — remove a cage counter from this creature", effects.SeerOfTheBrightSideUpkeep),
		},
	})
}
