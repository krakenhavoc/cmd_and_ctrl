package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Elven Riders — Creature — Elf {3}{G}{G}, 3/3 (Legends, S82 OLD gap c025,
// #5639):
//
//	"This creature can't be blocked except by Walls and/or creatures with
//	 flying."
//
// Spire Tracer's block rule with Walls added to the allowed blockers. A
// blocker's types and keywords are read as blockers are declared (CR 509.1b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9a6ff511-3c8f-446e-8cad-b8997a753958",
		Name:         "Elven Riders",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedExceptBy(effects.OnSelf(), effects.Or(effects.OfCreatureType("Wall"), effects.HasKeyword("flying")), "Walls and/or creatures with flying"),
		},
	})
}
