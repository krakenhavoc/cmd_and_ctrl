package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gustcloak Runner — Creature — Human Soldier {W}, 1/1 (Onslaught, S82 gap batch
// d045, #5610):
//
//	"Whenever this creature becomes blocked, you may untap it and remove it from
//	 combat."
//
// Gustcloak Sentinel's once-per-attacker "becomes blocked" trigger, optional as
// it resolves (CR 603.5); accepting untaps it and removes it from combat (CR 506.4).
//
// No simplification.
func init() {
	const name = "Gustcloak Runner"
	effects.Register(effects.Spec{
		OracleID:     "0f485ea1-af00-4f6c-8e70-103ba172aa18",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.MayUntapAndRemoveFromCombat(name, effects.ThisBecameBlockedEvent)},
	})
}
