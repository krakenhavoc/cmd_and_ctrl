package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Infinite Authority — Enchantment — Aura {W}{W}{W} (Legends, S82 OLD batch 870):
//
//	"Enchant creature
//	 Whenever enchanted creature blocks or becomes blocked by a creature with
//	 toughness 3 or less, destroy the other creature at end of combat. At the
//	 beginning of the next end step, if that creature was destroyed this way,
//	 put a +1/+1 counter on the first creature."
//
// One trigger for each blocker-attacker pair that names the enchanted creature
// (CR 509.3b, 509.3d), fired when the other creature's toughness is 3 or less as
// the block is declared. As it resolves it records both creatures as the objects
// they are (CR 400.7) and schedules the destruction for the beginning of the end
// of combat step (CR 511.2); if the other creature is not on the battlefield
// afterwards, a second delayed trigger puts the +1/+1 counter on the first
// creature at the next end step. A creature that was regenerated, or is
// indestructible, was not destroyed, and so gives no counter.
//
// No simplification.
func init() {
	const label = "Infinite Authority — destroy the other creature at end of combat"
	effects.Register(effects.Spec{
		OracleID:     "b4faba1a-23db-4678-9ce6-a7816105f22a",
		Name:         "Infinite Authority",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventBlock},
			AppliesTo: effects.OldB870InfiniteAuthorityPair,
			Key:       label,
			Build:     effects.OldB870InfiniteAuthorityBuild(label),
			Effect:    effects.OldB870InfiniteAuthoritySchedule(label),
		}},
	})
}
