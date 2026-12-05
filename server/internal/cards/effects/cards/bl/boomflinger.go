package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Boomflinger — Artifact — Contraption (Unstable, S82 GAP7 f145, #6479):
//
//	"Whenever you crank this Contraption, roll two six-sided dice. This
//	 Contraption deals damage to target player or planeswalker equal to the
//	 difference between those results."
//
// The roll goes through the engine's dice door, so a replacement of the
// roll applies and the rest waits for its answer; the difference is the two
// kept results' (CR 706.2). Equal results deal no damage.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f5af85a0-73be-4210-89ae-357e8966cd91",
		Name:         "Boomflinger",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Boomflinger", func(g *game.Game, item *game.StackItem) error {
				return effects.RollDice{Sides: 6, N: 2, Then: boomflingerRolled}.Apply(effects.NewContext(g, item))
			}), effects.TargetPlayerOrPlaneswalker()),
		},
	})
}

// boomflingerRolled deals the difference. An on-disk key.
var boomflingerRolled = effects.DiceTail("dice/s82-gap7-f145-boomflinger", func(ctx *effects.Context, rolls []int) error {
	t, ok := ctx.ClauseTarget(0)
	if !ok || len(rolls) < 2 {
		return nil
	}
	return effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: max(rolls[0], rolls[1]) - min(rolls[0], rolls[1])}.Apply(ctx)
})
