package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Traveling Plague — Enchantment — Aura {3}{B}{B} (Odyssey, #5613):
//
//	"Enchant creature
//	 At the beginning of each upkeep, put a plague counter on this Aura.
//	 Enchanted creature gets -1/-1 for each plague counter on this Aura.
//	 When enchanted creature leaves the battlefield, that creature's controller
//	 returns this Aura from its owner's graveyard to the battlefield."
//
// The counter goes on at every upkeep, whoever's. The -1/-1 is a layer 7c modify
// read live from the Aura's counters. The leaves-the-battlefield trigger is the
// Aura's, harvested while it is still attached (Necrotic Plague's): the creature's
// controller as it last was picks the creature the returned Aura enchants
// (CR 303.4f), and the Aura returns under its owner's control, only if it is
// still in the graveyard when the trigger resolves. It returns with no counters.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "371e8e29-f569-4b23-bae4-cf89e5b09fd3",
		Name:         "Traveling Plague",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Static:       []game.StaticAbility{effects.OldD023TravelingPlagueMinus()},
		Triggered: []game.TriggeredAbility{
			effects.AtEachUpkeep("Traveling Plague — put a plague counter on this Aura", effects.PutACounterOnThis("plague")),
			effects.WhenEnchantedCreatureLeavesTheBattlefield("Traveling Plague — that creature's controller returns this Aura from the graveyard", effects.OldD023TravelingPlagueReturn),
		},
	})
}
