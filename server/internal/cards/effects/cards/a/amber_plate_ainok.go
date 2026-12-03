package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Amber-Plate Ainok — Creature — Dog Mercenary {1}{G}, 2/2 (Alchemy:
// Tarkir: Dragonstorm; S82 GAP7 batch f192, #6479):
//
//	"Double team
//	 At the beginning of your second main phase, if this creature is
//	 tapped, it endures 1."
//
// Double team is the engine keyword (S7-15, game/double_team.go). The
// second trigger is Survival's shape (an intervening "if" asked as the
// phase begins and again as it resolves, CR 603.4) with endure (CR
// 701.63a: a +1/+1 counter on it or a 1/1 white Spirit token).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2579d430-e22c-4cb2-b7a6-113e8f2e4519",
		Name:            "Amber-Plate Ainok",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDoubleTeam},
		Triggered: []game.TriggeredAbility{
			effects.Survival("Amber-Plate Ainok — if this creature is tapped, it endures 1", effects.ThisEndures("Amber-Plate Ainok", 1)),
		},
	})
}
