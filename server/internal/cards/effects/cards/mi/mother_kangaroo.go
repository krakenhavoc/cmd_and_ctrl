package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mother Kangaroo — Host Creature — Kangaroo {4}{G}, 1/1 (Unstable, S82 GAP7 f153, #6479):
//
//	"When this creature enters, roll a six-sided die. Put a number of +1/+1
//	 counters on this creature equal to the result."
//
// A host (S7-09, game/augment.go): the enters trigger is its host ability. The counters go on only while this is still the creature that entered (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f186865d-a7f2-4813-bb24-dec845532728",
		Name:         "Mother Kangaroo",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.WhenThisEnters("Mother Kangaroo — roll a six-sided die; put that many +1/+1 counters on this creature", func(g *game.Game, item *game.StackItem) error {
				return effects.RollDice{Sides: 6, N: 1, Then: motherKangarooRolled}.Apply(effects.NewContext(g, item))
			})),
		},
	})
}

// motherKangarooRolled puts the counters. An on-disk key: never renamed,
// never reused.
var motherKangarooRolled = effects.DiceTail("dice/mother-kangaroo-counters", func(ctx *effects.Context, rolls []int) error {
	if !effects.OnBattlefield(ctx.Game, ctx.Source()) || ctx.IsNewSourceObject(ctx.Source()) {
		return nil
	}
	return effects.AddCounter{Target: ctx.Source(), Kind: game.CounterPlusOne, N: rolls[0]}.Apply(ctx)
})
