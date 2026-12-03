package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hard Hat Area — Artifact — Contraption (Unstable, S82 GAP7 f147, #6479):
//
//	"Whenever you crank this Contraption, roll two six-sided dice. This
//	 Contraption assembles a number of Contraptions equal to the difference
//	 between those results. (To assemble a Contraption, put the top card of
//	 your Contraption deck face up onto one of your sprockets.)"
//
// The roll goes through the engine's dice door, so a replacement of the
// roll applies; the difference is the two kept results'. Equal results
// assemble nothing. The Contraption is no Rigger, so nothing doubles it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7802dd26-b9fe-4b5f-bcab-f46ca92f64c9",
		Name:         "Hard Hat Area",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCrankThis("Hard Hat Area", effects.Do(effects.RollDice{Sides: 6, N: 2, Then: hardHatAreaRolled})),
		},
	})
}

// hardHatAreaRolled assembles the difference. An on-disk key.
var hardHatAreaRolled = effects.DiceTail("dice/s82-gap7-f147-hard-hat-area", func(ctx *effects.Context, rolls []int) error {
	if len(rolls) < 2 {
		return nil
	}
	n := max(rolls[0], rolls[1]) - min(rolls[0], rolls[1])
	if n <= 0 {
		return nil
	}
	return effects.Assemble{N: n}.Apply(ctx)
})
