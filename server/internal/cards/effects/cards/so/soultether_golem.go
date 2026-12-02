package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Soultether Golem — Artifact Creature — Golem {2}, 3/3 (Future Sight, #5594):
//
//	"Vanishing 1 (This creature enters with a time counter on it. At the
//	 beginning of your upkeep, remove a time counter from it. When the last is
//	 removed, sacrifice it.)
//	 Whenever another creature you control enters, put a time counter on this
//	 creature."
//
// Waning Wurm's vanishing (CR 702.63a) with a second trigger on
// another creature entering under your control that adds a time counter to this
// permanent, so the Golem outlasts the upkeep that would have sacrificed it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0544de10-b409-469b-ae96-b88e9452f26f",
		Name:         "Soultether Golem",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.Cmdr2B17VanishingEntry(1)},
		Triggered: append(effects.Cmdr2B17VanishingTriggers(),
			effects.WheneverAnotherCreatureEntersUnderYourControl("Soultether Golem — put a time counter on this creature", effects.Do(effects.CounterOnThis{Kind: game.CounterTime, N: 1}))),
	})
}
