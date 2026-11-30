package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Angelic Voices — Enchantment {2}{W}{W} (Legends, S82 OLD batch 871):
//
//	"Creatures you control get +1/+1 as long as you control no nonartifact,
//	 nonwhite creatures."
//
// A layer 7c anthem over the controller's creatures with a condition read on every
// recompute: the controller controls no creature that is neither an artifact
// nor white (colorless nonartifact creatures count against it).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3485109b-251f-4bef-a069-308031f47912",
		Name:         "Angelic Voices",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.OldB871AngelicVoices()},
	})
}
