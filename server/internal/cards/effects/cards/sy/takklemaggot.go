package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Takklemaggot — Enchantment — Aura {2}{B}{B} (Legends, S82 OLD batch 869):
//
//	"Enchant creature
//	 At the beginning of the upkeep of enchanted creature's controller, put a
//	 -0/-1 counter on that creature.
//	 When enchanted creature dies, that creature's controller chooses a creature
//	 that this card could enchant. If the player does, return this card to the
//	 battlefield under your control attached to that creature. If they don't,
//	 return this card to the battlefield under your control as a non-Aura
//	 enchantment. It loses "enchant creature" and gains "At the beginning of
//	 that player's upkeep, this enchantment deals 1 damage to that player.""
//
// The upkeep trigger is Apathy's (the enchanted creature's controller's upkeep).
// The dies trigger is the #6235 seam: effects.AuraReturnsOnHostDeath with
// effects.ChosenPlayerUpkeepDamageGrant.
//
// No simplification.
func init() {
	const name = "Takklemaggot"
	const grant = "takklemaggot/upkeep-damage"
	effects.Register(effects.Spec{
		OracleID:     "31d01633-86f8-4a3f-9c28-f6968e056ba3",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Grants:       []effects.AbilityGrant{effects.ChosenPlayerUpkeepDamageGrant(grant, 1, name)},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, effects.UpkeepOfEnchantedCreaturesController,
				name+" — put a -0/-1 counter on that creature", effects.OldB869MinusCounterOnEnchanted),
			effects.AuraReturnsOnHostDeath(name, grant),
		},
	})
}
