package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Street Savvy — Enchantment — Aura {G} (Dissension, S82 gap batch d075, #5598):
//
//	"Enchant creature
//	 Enchanted creature gets +0/+2 and can block creatures with landwalk
//	 abilities as though they didn't have those abilities."
//
// The +0/+2 is the attached pump. The waiver is a block rule printed by the Aura
// (game.BlockRule.HostIgnoresLandwalk, a new flag beside Staff of the Ages's
// IgnoreAllLandwalk): it applies only when the enchanted creature is the blocker
// and only to the landwalk evasion of CR 702.14c, read off the Aura's current
// host, so it lapses with the Aura and no other creature gets it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5d13386e-faac-4440-96c3-11c60872ceec",
		Name:         "Street Savvy",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.PumpAttached(0, 2)},
		BlockRules:   []game.BlockRule{effects.EnchantedCreatureCanBlockIgnoringLandwalk()},
	})
}
