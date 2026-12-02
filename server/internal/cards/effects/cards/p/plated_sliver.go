package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Plated Sliver — Creature — Sliver {W}, 1/1 (Legions, S82 OLD gap batch d035,
// #5609):
//
//	"All Sliver creatures get +0/+1."
//
// A tribal anthem with neither "other" nor "you control": every Sliver creature
// at the table, this one and an opponent's included, gets +0/+1 (layer 7c, CR
// 613.4c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "89d9641c-84a4-41df-af1f-5b552305e895",
		Name:         "Plated Sliver",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Sliver"}}, 0, 1),
		},
	})
}
