package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Echoing Calm — Instant {1}{W} (Darksteel, S82 OLD, #5605):
//
//	"Destroy target enchantment and all other enchantments with the same name as
//	 that enchantment."
//
// Bile Blight's shape: the target is a real target (CR 115.1), the others are not,
// so hexproof on one copy changes nothing. The set is the target plus every other
// enchantment sharing its post-layer name as the spell resolves; with the target
// illegal the spell does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d0bc217b-1149-4a33-a4a1-29e07597dc41",
		Name:         "Echoing Calm",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target enchantment", effects.Enchantment()),
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.EchoingDestroyAllWithTheTargetsName(ctx, effects.Enchantment())
		},
	})
}
