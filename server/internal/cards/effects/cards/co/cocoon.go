package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cocoon — Enchantment — Aura {G} (Legends, S82 OLD batch 870):
//
//	"Enchant creature you control
//	 When this Aura enters, tap enchanted creature and put three pupa counters
//	 on this Aura.
//	 Enchanted creature doesn't untap during your untap step if this Aura has a
//	 pupa counter on it.
//	 At the beginning of your upkeep, remove a pupa counter from this Aura. If
//	 you can't, sacrifice it, put a +1/+1 counter on enchanted creature, and
//	 that creature gains flying."
//
// The enters trigger taps the host and counts three pupa counters on the Aura;
// the untap bar reads the Aura's counters as the untap step is processed
// (Apathy's restriction, gated on the Aura's own counters); the upkeep is the
// Aura controller's. Out of counters, the Aura is sacrificed and the creature
// it enchanted gets the counter and flying for good (no duration).
//
// No simplification.
func init() {
	const name = "Cocoon"
	effects.Register(effects.Spec{
		OracleID:              "9e35d450-00af-4f40-a4ee-bc7844ff5628",
		Name:                  name,
		Completeness:          effects.CompletenessFull,
		Targets:               effects.EnchantCreature(effects.YouControl()),
		Purpose:               game.Purpose{Aura: game.AuraBenefit},
		UntapStepRestrictions: []game.UntapStepRestriction{effects.OldB870PupaHoldsItDown()},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — tap enchanted creature and put three pupa counters on this Aura", effects.OldB870TapEnchantedAndPutPupaCounters),
			effects.AtYourUpkeep(name+" — remove a pupa counter from this Aura, or sacrifice it", effects.OldB870CocoonUpkeep),
		},
	})
}
