package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wall of Putrid Flesh — Creature — Wall {2}{B}, 2/4 (Legends, S82 OLD batch 875, #5639):
//
//	"Defender
//	 Protection from white
//	 Prevent all damage that would be dealt to this creature by enchanted creatures."
//
// A standing CR 615 prevention (OldB875PreventDamageFromEnchantedCreatures): the damage's source
// is a creature with an Aura attached to it as the damage would be dealt.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e31d4be7-cd24-4287-b8ca-66f8612731a6",
		Name:            "Wall of Putrid Flesh",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender", "protection from white"},
		Replacements: []game.ReplacementEffect{
			effects.OldB875PreventDamageFromEnchantedCreatures("Wall of Putrid Flesh — prevent all damage that would be dealt to it by enchanted creatures"),
		},
	})
}
