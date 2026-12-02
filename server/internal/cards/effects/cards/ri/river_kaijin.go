package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// River Kaijin — Creature — Spirit {2}{U}, 1/4 (Champions of Kamigawa, S82 OLD gap
// batch d116, #5603):
//
// A vanilla creature: no rules text, so the spec is its identity.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ef5ad351-6167-4e3a-a9cd-3ae22ec8d638",
		Name:         "River Kaijin",
		Completeness: effects.CompletenessFull,
	})
}
