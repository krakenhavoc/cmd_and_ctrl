package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Venom — Enchantment — Aura {1}{G}{G} (The Dark, S82 OLD b860, #5638):
//
//	"Enchant creature
//	 Whenever enchanted creature blocks or becomes blocked by a non-Wall creature, destroy the other
//	 creature at end of combat."
//
// Rock Basilisk's pair trigger, read off the creature the Aura is attached to: one trigger for each
// blocker-attacker pair it is in with a non-Wall creature, recording the other creature as the object it
// was (CR 400.7) and destroying it at the beginning of the end of combat step if it is still that object.
// Whether the other creature is a Wall is read through the layered view.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ee55ca31-73f3-4e9d-8373-0a44009a25bd",
		Name:         "Venom",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered: []game.TriggeredAbility{
			effects.OldB860VenomTrigger("Venom — destroy the other creature at end of combat"),
		},
	})
}
