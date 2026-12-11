package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aether Web — Enchantment — Aura {1}{G} (Time Spiral, S82 OLD gap batch
// d093, #5596):
//
//	"Flash
//	 Enchant creature
//	 Enchanted creature gets +1/+1, has reach, and can block creatures with
//	 shadow as though they didn't have shadow."
//
// Arcane Flight's pump and keyword grant, plus the shadow waiver Heartwood
// Dryad prints for itself, read here off the Aura for the creature it is
// attached to (BlockRule.ShadowForHost, CR 702.28b). The host does not gain
// shadow.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "97e7778f-971c-4425-8f6d-f4ff3fae000f",
		Name:            "Aether Web",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Targets:         effects.EnchantCreature(),
		Purpose:         game.Purpose{Aura: game.AuraBenefit, Answers: game.AnswerPump},
		Static:          []game.StaticAbility{effects.PumpAttached(1, 1), effects.GrantToAttached("reach")},
		BlockRules:      []game.BlockRule{effects.EnchantedCanBlockShadowAsThoughItDidntHaveShadow()},
	})
}
