package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gustcloak Skirmisher — Creature — Bird Soldier {3}{W}, 2/3 (Onslaught, S82 gap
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
	const name = "Gustcloak Skirmisher"
	effects.Register(effects.Spec{
		OracleID:        "5c9f4fde-b96f-41bf-b214-f83511df1f8e",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered:       []game.TriggeredAbility{effects.MayUntapAndRemoveFromCombat(name, effects.ThisBecameBlockedEvent)},
	})
}
