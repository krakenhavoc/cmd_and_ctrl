package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dunerider Outlaw — Creature — Human Rebel Rogue {B}{B}, 1/1 (Planar Chaos,
// #5595, S82 gap batch d082):
//
//	"Protection from green
//	 At the beginning of each end step, if this creature dealt damage to an
//	 opponent this turn, put a +1/+1 counter on it."
//
// Whirling Dervish's trigger, kept to damage to an opponent (the engine's
// per-source damage tally), an intervening "if" (CR 603.4).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "934808a1-31d9-4b82-9626-5f1286a52f1d",
		Name:            "Dunerider Outlaw",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"protection from green"},
		Triggered:       []game.TriggeredAbility{effects.GrowAtEachEndStepIfItDealtDamageToAnOpponent("Dunerider Outlaw")},
	})
}
