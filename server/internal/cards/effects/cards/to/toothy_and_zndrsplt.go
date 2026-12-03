package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Toothy and Zndrsplt — Legendary Creature — Homunculus Illusion {3}{U}, 2/2
// (Unknown Event, S82 gap7 f026):
//
//	"Whenever you win a coin flip, put a +1/+1 counter on Toothy and
//	 Zndrsplt.
//	 At the beginning of combat on your turn, flip a coin until you lose a
//	 flip.
//	 When Toothy and Zndrsplt leaves the battlefield, draw a card for each
//	 +1/+1 counter on Toothy and Zndrsplt."
//
// The flip chain is Okaun's (BbdFlipUntilYouLose): each won flip asks the
// next call, and every won flip is an EventFlipCoin the first trigger sees.
// The leaves-the-battlefield draw reads the counters it had as it left (CR
// 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "72bc92c8-634c-4749-9cee-50e683e1247a",
		Name:         "Toothy and Zndrsplt",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouWinACoinFlip("Toothy and Zndrsplt — put a +1/+1 counter on it",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
			effects.AtBeginningOfYourCombat("Toothy and Zndrsplt — flip a coin until you lose a flip",
				effects.BbdFlipUntilYouLose("Toothy and Zndrsplt — call the coin flip (flip until you lose)")),
			effects.WhenThisLeaves("Toothy and Zndrsplt — draw a card for each +1/+1 counter on it", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				info, ok := ctx.SourcePermanent()
				if !ok {
					return nil
				}
				return effects.DrawCards{N: info.Counters[game.CounterPlusOne]}.Apply(ctx)
			}),
		},
	})
}
