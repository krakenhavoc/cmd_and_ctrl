package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tawnos — Vanguard (Vanguard, hand +3, life -4):
//
//	"You may cast artifact, creature, and enchantment spells as though they had flash."
//
// A vanguard card in its owner's command zone (CR 902.7, ADR 0232).
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4fea0034-ff61-4afd-bf54-b02821efdc86",
		Name:         "Tawnos",
		Completeness: effects.CompletenessFull,
		CastTimings: []game.CastTimingRule{
			effects.CastKindAsThoughFlash(game.PermissionFilter{CardTypesAny: "artifact creature enchantment"},
				"You may cast artifact, creature, and enchantment spells as though they had flash."),
		},
	})
}
