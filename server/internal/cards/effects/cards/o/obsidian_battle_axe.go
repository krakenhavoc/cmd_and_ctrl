package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Obsidian Battle-Axe — Kindred Artifact — Warrior Equipment {3} (Morningtide, #5592):
//
//	"Equipped creature gets +2/+1 and has haste.
//	 Whenever a Warrior creature enters, you may attach this Equipment to it.
//	 Equip {3}"
//
// Stormrider Rig's shape: a pump and a haste grant on the equipped creature, and
// the optional attach for a Warrior of any player.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e015ea73-8260-4dd7-9531-7d5cbff9a1e7",
		Name:         "Obsidian Battle-Axe",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.PumpAttached(2, 1), effects.GrantToAttached("haste")},
		Triggered:    []game.TriggeredAbility{effects.OldD059AttachToAnEnteringSubtype("Obsidian Battle-Axe", "Warrior")},
		Activated:    []effects.ActivatedAbility{effects.EquipAbility("{3}")},
	})
}
