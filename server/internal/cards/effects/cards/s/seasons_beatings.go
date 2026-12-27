package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Season's Beatings — Sorcery {R}{R}{R}{R} (Holiday Hijinks, S82 gap7 batch f044, #6479):
//
//	"Family gathering — Each creature target player controls deals damage equal to its power to
//	 another random creature that player controls."
//
// Each creature picks its own random other creature from the persisted pick stream, then all the
// damage is dealt (see OldF044SeasonsBeatings). The ability word has no rules meaning (CR 207.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d3c36e20-3c6c-423a-a9ba-8e8bd7b735e6",
		Name:         "Season's Beatings",
		Purpose:      game.Purpose{HitsUntargetedPermanents: true},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve:    effects.OldF044SeasonsBeatings,
	})
}
