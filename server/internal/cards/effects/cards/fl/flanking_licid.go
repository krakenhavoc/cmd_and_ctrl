package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Flanking Licid — Summon Licid {1}{R}, 1/1 (Mystery Booster 2 playtest,
// #5465):
//
//	"{R}, {T}: Flanking Licid loses this ability and becomes a creature
//	 enchantment that reads "Enchanted creature gains flanking" instead of a
//	 creature. Move Flanking Licid onto target creature. You may pay {R} to
//	 end this effect."
//
// "Summon Licid" is the obsolete creature type line (CR Glossary, "Summon
// (Obsolete)"), which game.ParseTypeLine reads as Creature — Licid. The rest
// is the licid seam (#5781, CR 116.2c) in its oldest wording: "a creature
// enchantment … instead of a creature" is an Aura with enchant creature, and
// "Enchanted creature gains flanking" is Gliding Licid's grant with flanking
// (CR 702.25a), which the engine runs for any creature that has it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "36596e3b-786c-40b7-94e7-333513e393ac",
		Name:         "Flanking Licid",
		Completeness: effects.CompletenessFull,
		ReturnedAura: effects.EnchantCreature(),
		Static:       append(effects.LicidForm(0), effects.GrantToAttached("flanking")),
		Activated:    []effects.ActivatedAbility{effects.LicidAbility("{R}", "{R}")},
	})
}
