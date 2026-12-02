package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gustcloak Harrier — Creature — Bird Soldier {1}{W}{W}, 2/2 (Onslaught, S82 gap
// batch d045, #5610):
//
//	"Flying
//	 Whenever this creature becomes blocked, you may untap it and remove it from
//	 combat."
//
// Gustcloak Sentinel's once-per-attacker "becomes blocked" trigger, optional as
// it resolves (CR 603.5); accepting untaps it and removes it from combat (CR 506.4).
//
// No simplification.
func init() {
	const name = "Gustcloak Harrier"
	effects.Register(effects.Spec{
		OracleID:        "7f34f6b4-18ef-40d7-a599-5c29ba468b89",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered:       []game.TriggeredAbility{effects.MayUntapAndRemoveFromCombat(name, effects.ThisBecameBlockedEvent)},
	})
}
