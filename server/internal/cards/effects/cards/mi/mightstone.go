package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mightstone — Artifact {4} (Antiquities, S82 OLD b887, #5640):
//
//	"Attacking creatures get +1/+0."
//
// A layer 7c static over every attacking creature, whoever controls it; a creature that stops attacking,
// or is removed from combat, loses it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2f578020-9b39-4c61-8b0b-6d29187e022a",
		Name:         "Mightstone",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.OldB887AttackingCreaturesGet(1)},
	})
}
