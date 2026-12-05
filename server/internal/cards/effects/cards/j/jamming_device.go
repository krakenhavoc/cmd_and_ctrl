package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jamming Device — Artifact — Contraption (Unstable, S82 GAP7 f147, #6479):
//
//	"Whenever you crank this Contraption, creatures target player controls
//	 get -1/-1 until end of turn."
//
// The creatures are those the player controls as the trigger resolves,
// locked then (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2426a8f9-2864-47a0-8004-0adb9eb4c4d6",
		Name:         "Jamming Device",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepMinus, Amount: 1, OpponentsOnly: true}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Jamming Device", jammingDeviceResolve), effects.TargetPlayer("target player")),
		},
	})
}

func jammingDeviceResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok || t.Kind != game.TargetPlayer {
		return nil
	}
	return effects.BoostUntilEOT{
		Match: effects.And(effects.Creature(), effects.ControlledByPlayer(t.ID)),
		Power: -1, Toughness: -1, Label: "Jamming Device — -1/-1",
	}.Apply(ctx)
}
