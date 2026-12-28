package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Terashi's Cry — Sorcery — Arcane {3}{W} (Champions of Kamigawa, #5603):
// "Tap up to three target creatures." Tidal Surge's tap over its targets.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "64212311-9d66-4c25-8cf0-88ae4cac132f",
		Name:         "Terashi's Cry",
		Purpose:      game.Purpose{Targets: game.ForTargets(effects.TapsTarget(0)), EmptyWhen: game.EmptyWithoutTargets},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("up to three target creatures").WithCount(0, 3),
		OnResolve:    effects.S82OldB735TapEachTarget,
	})
}
