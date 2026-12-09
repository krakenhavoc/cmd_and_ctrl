package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mystic Restraints — Enchantment — Aura {2}{U}{U} (Champions of Kamigawa, S82
// OLD gap batch d114, #5603):
//
//	"Flash
//	 Enchant creature
//	 When this Aura enters, tap enchanted creature.
//	 Enchanted creature doesn't untap during its controller's untap step."
//
// Encase in Ice without the colour restriction: the tap on entry is
// Claustrophobia's and the untap-step rule is read off the attached creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "efb91243-2617-495f-adb0-1c26a669fb80",
		Name:                  "Mystic Restraints",
		Completeness:          effects.CompletenessFull,
		PrintedKeywords:       []string{"flash"},
		Targets:               effects.EnchantCreature(),
		Purpose:               game.Purpose{Aura: game.AuraHarm, Answers: game.AnswerRestrict},
		UntapStepRestrictions: []game.UntapStepRestriction{effects.EnchantedDoesntUntap()},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Mystic Restraints — tap enchanted creature", effects.TapEnchantedCreatureOnEntry),
		},
	})
}
