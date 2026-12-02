package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stasis Cocoon — Enchantment — Aura {1}{W} (Fifth Dawn, #5604):
//
//	"Enchant artifact
//	 Enchanted artifact can't attack or block, and its activated abilities
//	 can't be activated."
//
// Arrest's restriction over an artifact: can't attack or block, and neither
// an activated ability nor a mana ability can be activated.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ba11db54-149d-427e-b9ff-d1e29bbcbb11",
		Name:         "Stasis Cocoon",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("enchant artifact", effects.Artifact()),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Static: []game.StaticAbility{
			effects.RestrictAttached(game.CantAttackOrBlock | game.CantActivate | game.CantActivateMana),
		},
	})
}
