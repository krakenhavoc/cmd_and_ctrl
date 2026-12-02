package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gustcloak Savior — Creature — Bird Soldier {4}{W}, 3/4 (Onslaught, S82 gap batch
// d045, #5610):
//
//	"Flying
//	 Whenever a creature you control becomes blocked, you may untap that creature
//	 and remove it from combat."
//
// Gustcloak Sentinel's trigger over every creature its controller controls: one
// trigger per attacker that becomes blocked (CR 509.3c), optional as it resolves
// (CR 603.5); accepting untaps that creature and removes it from combat (CR 506.4).
//
// No simplification.
func init() {
	const name = "Gustcloak Savior"
	effects.Register(effects.Spec{
		OracleID:        "3d5205ad-6fd0-4afc-b817-c86b6bddb325",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered:       []game.TriggeredAbility{effects.MayUntapAndRemoveFromCombat(name, effects.YourCreatureBecameBlocked)},
	})
}
