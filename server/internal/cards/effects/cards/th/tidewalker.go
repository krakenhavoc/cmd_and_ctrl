package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tidewalker — Creature — Elemental {2}{U}, */* (Planar Chaos, S82, #5595):
//
//	"This creature enters with a time counter on it for each Island you
//	 control.
//	 Vanishing (At the beginning of your upkeep, remove a time counter from
//	 this creature. When the last is removed, sacrifice it.)
//	 Tidewalker's power and toughness are each equal to the number of time
//	 counters on it."
//
// Vanishing's upkeep and sacrifice triggers are the shared pair
// (Cmdr2B17VanishingTriggers); its entry clause is the counted
// enters-with-counters replacement, read as the permanent enters. The size is
// a characteristic-defining ability over the time counters.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3cc857b4-3cc7-44d5-9c51-ef819d1289c6",
		Name:         "Tidewalker",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.B19EntersWithCountersCounted(game.CounterTime, effects.OldD085IslandsYouControl,
				"Tidewalker enters with a time counter on it for each Island you control"),
		},
		Triggered: effects.Cmdr2B17VanishingTriggers(),
		Static:    []game.StaticAbility{effects.OldD085TimeCountersPT("Power and toughness are each equal to the number of time counters on it.")},
	})
}
