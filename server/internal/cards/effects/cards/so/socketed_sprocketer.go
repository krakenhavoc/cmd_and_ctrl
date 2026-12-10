package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Socketed Sprocketer — Artifact Creature — Cyborg Knight {U}, 1/1
// (Unstable, S82 GAP9 h010, seam S9-03, #6479):
//
//	"{T}: Uninstall all results from this creature, then roll a six-sided
//	 die. Install the result on this creature. (Put the die on this
//	 creature.)
//	 You may uninstall a result from this creature to use it for a die you
//	 rolled.
//	 Uninstall a 6 from this creature: Draw a card."
//
// S9-03's stored results (game.Card.StoredDice, game/dice_stored.go). The
// first ability empties the store and rolls a d6 through the one dice door;
// the kept result (CR 706.2) is installed if the creature is still the
// object the ability came from (CR 400.7). The second is a modifier in the
// dice roll's window (game.DiceModifier.UseStored): after any die its
// controller rolls, they may uninstall one installed result and it becomes
// that die's natural result, considered with the rerolls (CR 706.2b). It
// is optional and has no other cost. The third's cost is
// game.AbilityCost.UninstallResult: an installed 6, removed as the ability
// is activated.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c1b73bc0-770d-4b58-b077-b47cc82d2438",
		Name:         "Socketed Sprocketer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{T}: Uninstall all results from this creature, then roll a six-sided die. Install the result on this creature.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.TapCost(),
				Effect: func(g *game.Game, item *game.StackItem) error {
					if effects.SourceIsStillThisPermanent(g, item) {
						g.SetStoredDiceForEffect(item.SourceCardID, nil)
					}
					return effects.RollDice{Sides: 6, N: 1, Then: socketedSprocketerInstall}.Apply(effects.NewContext(g, item))
				},
			},
			{
				Label:   "Uninstall a 6 from this creature: Draw a card.",
				Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1},
				Cost:    game.AbilityCost{UninstallResult: 6},
				Effect:  effects.Do(effects.DrawCards{N: 1}),
			},
		},
		DiceModifiers: []game.DiceModifier{{Label: "Socketed Sprocketer", UseStored: true}},
	})
}

// socketedSprocketerInstall installs the result. An on-disk key.
var socketedSprocketerInstall = effects.CardTail("dice/socketed-sprocketer-install", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 || !effects.SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
		return nil
	}
	ctx.Game.SetStoredDiceForEffect(ctx.Item.SourceCardID, []int{effects.DiceResult(o)})
	return nil
})
