package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Treetop Scout — Creature — Elf Scout {G}, 1/1 (Scourge, S82 gap batch d030,
// #5608):
//
//	"This creature can't be blocked except by creatures with flying."
//
// Spire Tracer's block rule over flying alone (CR 509.1b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f62d4910-4547-43f6-909c-fc6a86ecc922",
		Name:         "Treetop Scout",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedExceptBy(effects.OnSelf(), effects.HasKeyword("flying"), "creatures with flying"),
		},
	})
}
