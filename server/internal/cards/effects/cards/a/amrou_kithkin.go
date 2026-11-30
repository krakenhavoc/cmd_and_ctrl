package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Amrou Kithkin — Creature — Kithkin {W}{W}, 1/1 (Legends, S82 OLD batch 878,
// #5639):
//
//	"This creature can't be blocked by creatures with power 3 or greater."
//
// Rust-Shield Rampager's block rule over PowerGE(3), each blocker's power read as
// blockers are declared (CR 509.1b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "79644192-8f99-4d04-b151-6f74a4dbda0a",
		Name:         "Amrou Kithkin",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedBy(effects.OnSelf(), effects.PowerGE(3), "creatures with power 3 or greater"),
		},
	})
}
