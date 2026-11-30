package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Castle — Enchantment {3}{W} (Limited Edition Alpha, S82 OLD batch 903, #5642):
//
//	"Untapped creatures you control get +0/+2."
//
// Builder's Blessing's layer 7c anthem over untapped creatures, re-read every
// pass.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f3179c3c-7e53-44d2-b579-b9e677efe9d9",
		Name:         "Castle",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.B16Anthem(effects.UntappedCreatureYouControl, 0, 2)},
	})
}
