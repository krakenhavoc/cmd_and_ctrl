package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dee Kay, Finder of the Lost — {1}{U}{B} Legendary Creature — Zombie Employee
// 1/4 (Unfinity, S82 #6479):
//
//	"When Dee Kay enters, open an Attraction.
//	 Whenever you roll a 2, each opponent loses 1 life and you gain 1 life.
//	 Whenever you roll a 4, you may tap or untap target artifact or creature.
//	 Whenever you roll a 6, return target creature card from your graveyard to
//	 your hand."
//
// Three roll triggers, each reading a die's result with its modifier (CR 706.2).
// The "may" of the 4 is asked as the ability resolves (CR 603.5) and the tap or
// untap is the Merrow Reejerey choice.
//
// No simplification.
func init() {
	const name = "Dee Kay"
	effects.Register(effects.Spec{
		OracleID:     "e4a338d5-8cd5-4583-893b-ebbede2280c6",
		Name:         "Dee Kay, Finder of the Lost",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOpenAnAttraction(name),
			effects.WheneverYouRollAResultOf(2, name+" — each opponent loses 1 life and you gain 1 life",
				effects.Do(effects.EachOpponentLosesLife{N: 1}, effects.GainLife{Amount: 1})),
			effects.Optional(effects.Targeting(effects.WheneverYouRollAResultOf(4, name+" — you may tap or untap target artifact or creature",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.TapOrUntapPermanent(ctx, name, id)
				}),
				effects.TargetPermanent("target artifact or creature", effects.Or(effects.Artifact(), effects.Creature()))),
				name+" — tap or untap target artifact or creature?"),
			effects.Targeting(effects.WheneverYouRollAResultOf(6, name+" — return target creature card from your graveyard to your hand",
				effects.S82Mom16ReturnTargetToHand),
				effects.TargetCardInGraveyard("target creature card from your graveyard", effects.Creature(), effects.YouOwn())),
		},
	})
}
