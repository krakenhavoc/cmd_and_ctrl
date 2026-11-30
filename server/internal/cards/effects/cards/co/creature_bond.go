package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Creature Bond — Enchantment — Aura {1}{U} (Limited Edition Alpha, S82 OLD batch 896, #5642):
//
//	"Enchant creature
//	 When enchanted creature dies, this Aura deals damage equal to that creature's toughness to the
//	 creature's controller."
//
// Triggered while the Aura is still attached (the dies event comes before the state-based action
// that puts it into the graveyard); the toughness and the controller are read from the creature as
// it last existed on the battlefield (CR 608.2h), so a creature that died to -X/-X deals its
// printed-and-pumped toughness at the moment it died.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "70492e32-ba4d-4314-b016-892fb15f7a23",
		Name:         "Creature Bond",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered: []game.TriggeredAbility{
			effects.WhenEnchantedCreatureDies("Creature Bond — damage equal to its toughness to its controller", effects.S82OldB896DamageToItsControllerEqualToToughness),
		},
	})
}
