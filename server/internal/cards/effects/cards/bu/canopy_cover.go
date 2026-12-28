package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Canopy Cover — Enchantment — Aura {1}{G} (EDHREC rank 4308):
//
//	"Enchant creature
//	 Enchanted creature can't be blocked except by creatures with
//	 flying or reach.
//	 Enchanted creature can't be the target of spells or abilities
//	 your opponents control."
//
// Two mana of Voltron insurance: the commander gets most of the way
// past the ground and, more importantly, stops being a legal target
// for the removal spell that would two-for-one you. It is the second
// clause the card is played for, and the first that makes it green.
//
// THE SECOND CLAUSE IS NOT HEXPROOF. "Your opponents" are the AURA
// controller's opponents, where hexproof's are the creature's
// controller's (CR 702.11b), and the creature has no keyword for a
// Shadowspear to take away. It is Shielding Plax's restriction, read
// live off the Aura.
//
// THE FIRST CLAUSE IS A BLOCK RULE on the enchanted creature (#750,
// ADR 0045 addendum Decision 11): every blocker without flying or
// reach is refused at declaration, with a sentence that names the
// clause. Both keywords are read through the effective abilities, so
// a creature granted reach this turn can block it. Until #750 the
// clause was left out, because the only thing the engine could say
// was the unconditional "can't be blocked" — stronger than printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "5b84101e-7e23-437d-835c-409bc061ecbb",
		Name:                  "Canopy Cover",
		Completeness:          effects.CompletenessFull,
		Targets:               effects.EnchantCreature(),
		Purpose:               game.Purpose{Aura: game.AuraBenefit},
		TargetingRestrictions: []game.TargetingRestriction{effects.EnchantedCreatureCantBeTargetedByYourOpponents()},
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedExceptBy(effects.OnAttached(), effects.Or(effects.HasKeyword("flying"), effects.HasKeyword("reach")),
				"creatures with flying or reach"),
		},
	})
}
