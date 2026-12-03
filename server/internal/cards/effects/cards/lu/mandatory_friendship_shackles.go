package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mandatory Friendship Shackles — Artifact — Contraption (Unstable, S82
// GAP7 f148, #6479):
//
//	"Whenever you crank this Contraption, target creature gets -1/-1 until
//	 end of turn."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2759ad58-23ed-42b5-9d8a-c7052fe6ba2a",
		Name:         "Mandatory Friendship Shackles",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Mandatory Friendship Shackles", mandatoryFriendshipShacklesResolve), effects.TargetCreature("target creature")),
		},
	})
}

func mandatoryFriendshipShacklesResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.BoostUntilEOT{Target: t.ID, Power: -1, Toughness: -1, Label: "Mandatory Friendship Shackles — -1/-1"}.Apply(ctx)
}
