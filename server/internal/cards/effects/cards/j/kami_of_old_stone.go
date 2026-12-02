package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kami of Old Stone — Creature — Spirit {3}{W}, 1/7 (Champions of Kamigawa,
// #5603):
//
//	(no rules text)
//
// A vanilla creature: the Spec carries only its identity.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "575d08b2-3150-47d2-8f83-e8bb1f184c0f",
		Name:         "Kami of Old Stone",
		Completeness: effects.CompletenessFull,
	})
}
