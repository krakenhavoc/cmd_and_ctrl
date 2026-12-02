package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Withering Hex — Enchantment — Aura {B} (Onslaught, #5610):
//
//	"Enchant creature
//	 Whenever a player cycles a card, put a plague counter on this Aura.
//	 Enchanted creature gets -1/-1 for each plague counter on this Aura."
//
// Astral Slide's any-player cycling watch (CR 702.29f) putting a plague
// counter on the Aura, and Glacial Plating's per-counter pump on the
// enchanted creature, here a -1/-1 read live from the Aura's counters.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "96e41850-04a9-47bf-98a7-4238b25b1824",
		Name:         "Withering Hex",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Static:       []game.StaticAbility{effects.PumpAttachedPer(-1, -1, effects.OldD054PlagueCountersOnSource)},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCycle, effects.AnyPlayer, "Withering Hex — put a plague counter on this Aura", effects.PutACounterOnThis(effects.OldD054PlagueCounter)),
		},
	})
}
