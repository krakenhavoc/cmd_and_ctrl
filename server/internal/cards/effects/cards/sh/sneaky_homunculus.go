package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sneaky Homunculus — Creature — Homunculus Illusion {1}{U}, 1/1
// (Nemesis, #5618):
//
//	"This creature can't block or be blocked by creatures with power 2 or greater."
//
// Two block rules, one per side of the pair (CR 509.1b), against creatures whose power is 2 or greater as blockers
// are declared.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0b76bb3b-1ada-4c78-bd13-3464371d4fa0",
		Name:         "Sneaky Homunculus",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedByPowerAtLeast(effects.OnSelf(), 2),
			effects.CantBlockAttackers(effects.OnSelf(), effects.OnMatching(effects.PowerGE(2)), "it can't block creatures with power 2 or greater"),
		},
	})
}
