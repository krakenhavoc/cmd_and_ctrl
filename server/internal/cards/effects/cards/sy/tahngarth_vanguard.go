package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tahngarth — Vanguard (Vanguard, hand -1, life +7):
//
//	"Creatures you control have haste."
//
// A vanguard card in its owner's command zone (CR 902.7, ADR 0232).
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9abcb851-e4ca-4e7e-8e42-b50ff3c49aa5",
		Name:         "Tahngarth",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalKeywordGrant(effects.TribeFilter{YoursOnly: true}, "haste"),
		},
	})
}
