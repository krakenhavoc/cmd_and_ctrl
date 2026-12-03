package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Banding Sliver — Creature — Sliver {3}{W}{W}, 3/3 (Mystery Booster 2
// playtest, S82 gap7 f037, #6479):
//
//	"All Slivers have banding."
//
// A layer-6 keyword grant (CR 613.1f) of banding (CR 702.22) to every Sliver
// creature at the table, an opponent's and this one included (Battering
// Sliver's shape). The engine's banding rules (game/banding.go) read it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5b4ce4bd-fdfd-4476-a679-844953d71e15",
		Name:         "Banding Sliver",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalKeywordGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, game.KeywordBanding),
		},
	})
}
