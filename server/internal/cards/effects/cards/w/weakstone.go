package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Weakstone — Artifact {4} (Antiquities, S82 OLD b887, #5640):
//
//	"Attacking creatures get -1/-0."
//
// A layer 7c static over every attacking creature, whoever controls it (Mightstone's mirror); a creature
// that stops attacking, or is removed from combat, loses it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "004584f8-fd89-4a3e-9782-c117dbe1532b",
		Name:         "Weakstone",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.OldB887AttackingCreaturesGet(-1)},
	})
}
