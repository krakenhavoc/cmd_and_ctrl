package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Artifact Ward — Enchantment — Aura {W} (Antiquities, S82 OLD b887, #5640):
//
//	"Enchant creature
//	 Enchanted creature can't be blocked by artifact creatures.
//	 Prevent all damage that would be dealt to enchanted creature by artifact sources.
//	 Enchanted creature can't be the target of abilities from artifact sources."
//
// A block rule on the enchanted creature (artifact creatures can't block it), a CR 615 prevention judged on
// the damage source's types as it deals the damage, and a targeting restriction that refuses abilities, not
// spells, from artifact sources, whoever controls them.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9bd3a4bb-cc12-4e5f-a33f-77ab0c7788db",
		Name:         "Artifact Ward",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedBy(effects.OnAttached(), effects.And(effects.Creature(), effects.Artifact()), "artifact creatures"),
		},
		Replacements: []game.ReplacementEffect{
			effects.OldB887PreventDamageFromArtifactSources("Artifact Ward — prevent all damage that would be dealt to enchanted creature by artifact sources"),
		},
		TargetingRestrictions: []game.TargetingRestriction{
			effects.OldB887AbilitiesFromArtifactSourcesCantTargetEnchanted("Enchanted creature can't be the target of abilities from artifact sources."),
		},
	})
}
