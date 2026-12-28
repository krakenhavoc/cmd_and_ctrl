package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tattoo Ward — Enchantment — Aura {2}{W} (Odyssey, #5613):
//
//	"Enchant creature
//	 Enchanted creature gets +1/+1 and has protection from enchantments. This
//	 effect doesn't remove this Aura.
//	 Sacrifice this Aura: Destroy target enchantment."
//
// A +1/+1 modify (layer 7c) and a layer 6 protection instance minted with this
// Aura's own id, so the CR 704.5m check passes over it for this Aura alone (Black
// Ward's shape): it stays attached and falls off if the creature gets protection
// from enchantments from anything else. The sacrifice is the cost, so the
// destruction resolves with the Aura gone; it may target the Aura's own host's
// other enchantments, and any enchantment, whoever controls it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ddb44519-1345-4990-a8a5-30e91d274a35",
		Name:         "Tattoo Ward",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static: []game.StaticAbility{
			effects.PumpAttached(1, 1),
			effects.OldD022ProtectionWard("enchantments"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this Aura: Destroy target enchantment.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true},
			Cost:    effects.SacrificeThis(),
			Targets: effects.TargetPermanent("target enchantment", effects.Enchantment()),
			Effect:  effects.DestroyFirstLegalTarget,
		}},
	})
}
