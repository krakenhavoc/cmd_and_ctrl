package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Uncontrolled Infestation — Enchantment — Aura {1}{R} (Scourge, S82 gap batch
// d030, #5608):
//
//	"Enchant nonbasic land
//	 When enchanted land becomes tapped, destroy it."
//
// Brink of Disaster's trigger on an Aura that enchants a nonbasic land (CR
// 303.4, 205.4c): the permanent it enchants is read off the tap event, so a land
// that is tapped for mana, as a cost or by an effect all trigger it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1de91c79-e9e6-4e37-98ff-ed92fc89d4bc",
		Name:         "Uncontrolled Infestation",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPermanent(effects.NonbasicLand()),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventTapCard, game.EventAttack},
			AppliesTo: effects.EnchantedPermanentBecameTapped,
			Key:       "Uncontrolled Infestation — destroy the enchanted land",
			Effect:    effects.DestroyTheTappedEnchantedPermanent,
		}},
	})
}
