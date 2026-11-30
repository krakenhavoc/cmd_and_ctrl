package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Venarian Gold — Enchantment — Aura {X}{U}{U} (Legends, S82 OLD batch 869):
//
//	"Enchant creature
//	 When this Aura enters, tap enchanted creature and put X sleep counters on it.
//	 Enchanted creature doesn't untap during its controller's untap step if it
//	 has a sleep counter on it.
//	 At the beginning of the upkeep of enchanted creature's controller, remove a
//	 sleep counter from that creature."
//
// X is the value announced for the Aura spell (CR 107.3m), carried on the
// trigger. The untap bar reads the sleep counter as the untap step is
// processed, and the upkeep follows it, so X counters keep the creature down
// for X untap steps.
//
// No simplification.
func init() {
	const name = "Venarian Gold"
	effects.Register(effects.Spec{
		OracleID:              "5d7acb89-1778-409a-9e91-aaeadd13ca27",
		Name:                  name,
		Completeness:          effects.CompletenessFull,
		Targets:               effects.EnchantCreature(),
		Purpose:               game.Purpose{Aura: game.AuraHarm},
		UntapStepRestrictions: []game.UntapStepRestriction{effects.OldB869SleepingDoesntUntap()},
		Triggered: []game.TriggeredAbility{
			effects.OldB869SleepCounters(name + " — tap enchanted creature and put X sleep counters on it"),
			effects.On(game.EventBeginUpkeep, effects.UpkeepOfEnchantedCreaturesController,
				name+" — remove a sleep counter from that creature", effects.OldB869RemoveASleepCounter),
		},
	})
}
