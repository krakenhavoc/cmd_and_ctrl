package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stronghold Furnace — Plane — Rath (March of the Machine Commander, S82
// gap7 f003, #6479):
//
//	"If a source would deal damage to a permanent or player, it deals
//	 double that damage to that permanent or player instead.
//	 Whenever chaos ensues, Stronghold Furnace deals 1 damage to any
//	 target."
//
// A plane (ADR 0216 §6): its abilities function only while it is face up
// in the command zone (CR 901.7). The first is Furnace of Rath's
// replacement (CR 614.1a) read from the command zone, for every source and
// every recipient, controlled by the planar controller for the CR 616.1
// ordering. The chaos ability (CR 311.7) has the plane deal the damage, so
// its own replacement doubles it to 2.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ff76b576-8ad3-44f9-8043-80003a078e84",
		Name:         "Stronghold Furnace",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.F003DamageDoubled("Stronghold Furnace: double the damage")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverChaosEnsues("Stronghold Furnace — 1 damage to any target",
				effects.SourceDealsDamageToEachLegalTarget(1)), effects.TargetAny()),
		},
	})
}
