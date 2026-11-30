package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Animate Artifact — Enchantment — Aura {3}{U} (Limited Edition Alpha, S82 OLD batch 895, #5642):
//
//	"Enchant artifact
//	 As long as enchanted artifact isn't a creature, it's an artifact creature with power and
//	 toughness each equal to its mana value."
//
// One layer 4 static: if the types so far (CR 613.1d, in timestamp order) don't include creature,
// the artifact becomes one and its base power and toughness are its mana value, which a later
// layer 7b effect, a counter or a pump still changes. An artifact that is already a creature is
// left as it is.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2dd7a4dc-902a-4e85-8a3b-c96a898fba86",
		Name:         "Animate Artifact",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPermanent(effects.Artifact()),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.S82OldB895AnimateArtifact()},
	})
}
