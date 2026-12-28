package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Balduvian Barbarians — Creature — Human Barbarian {1}{R}{R}, 3/2 (Eighth Edition, #5607). No rules text.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "23720758-f572-45e3-9bec-f6d3b974d7f5",
		Name:         "Balduvian Barbarians",
		Completeness: effects.CompletenessFull,
	})
}
