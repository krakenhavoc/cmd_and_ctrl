package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Buxton, Decorated Host — Legendary Creature — Rabbit Noble {3}{G}{G}{W},
// 4/4 (Alchemy: Bloomburrow, S82 GAP7 batch f105, #6479):
//
//	"Convoke
//	 At the beginning of your end step, if you control a tapped creature,
//	 seek a nonland permanent card with mana value X or less, where X is the
//	 number of tapped creatures you control. Put that card onto the
//	 battlefield."
//
// Convoke is the cost-side keyword (CR 702.51). The trigger has an
// intervening "if" (CR 603.4): a tapped creature when the end step begins
// and again as it resolves. X is the number of tapped creatures as it
// resolves; the seek (seek.go, seam S7-03) picks one nonland permanent card
// of that mana value or less from the library at random and puts it onto
// the battlefield, not searching or shuffling.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f99b4c01-04f9-4ac1-b77e-e88f209b4e7e",
		Name:         "Buxton, Decorated Host",
		Completeness: effects.CompletenessFull,
		TapCost:      effects.Convoke(),
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfYou("you control a tapped creature", effects.YouControlATappedCreature,
				effects.AtYourEndStep("Buxton, Decorated Host — seek a nonland permanent card with mana value X or less and put it onto the battlefield",
					effects.Do(effects.Instruction(func(ctx *effects.Context) error {
						x := effects.B24TappedCreaturesControlled(ctx.Game, ctx.Controller())
						return effects.Seek{N: 1, Dest: game.ZoneBattlefield, Match: func(c game.Card) bool {
							return !c.IsLand() && c.IsPermanent() && c.ManaValue() <= x
						}}.Apply(ctx)
					})))),
		},
	})
}
