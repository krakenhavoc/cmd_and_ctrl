package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bringer of Green Zenith's Twilight — Creature — Phyrexian Bringer
// {X}{G}{G}, 2/2 (Unknown Event, S82 gap7 f053, #6479):
//
//	"You may pay {W}{U}{B}{R}{G} rather than pay this spell's mana cost.
//	 If you do, X is 5.
//	 Bringer of Green Zenith's Twilight enters the battlefield with X +1/+1
//	 counters on it. If X was 5 or greater, it enters with twice that many
//	 counters instead.
//	 When Bringer of Green Zenith's Twilight dies, shuffle it into its
//	 owner's library."
//
// "X is 5" is AlternativeCost.XIs, read by the cast, its price and the
// stack item. The counters read the announced X from the cast.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4128e107-34b3-4636-ab52-0c69fd6cad14",
		Name:         "Bringer of Green Zenith's Twilight",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		AlternativeCosts: []game.AlternativeCost{{
			Key:      "wubrg",
			Label:    "Pay {W}{U}{B}{R}{G} rather than pay this spell's mana cost. If you do, X is 5.",
			ManaCost: "{W}{U}{B}{R}{G}",
			XIs:      5,
		}},
		EntersWithCountersFromCast: []game.EntryCountersFromCast{{
			Kind: game.CounterPlusOne,
			Count: func(cast game.CastCounts) int {
				if cast.X >= 5 {
					return 2 * cast.X
				}
				return cast.X
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Bringer of Green Zenith's Twilight — shuffle it into its owner's library",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					dead := item.Trigger.Event.CardID
					if !effects.DiedCardStillInGraveyard(ctx, dead) {
						return nil
					}
					if err := (effects.ReturnFromGraveyard{Target: dead, Dest: game.ZoneLibrary}).Apply(ctx); err != nil {
						return err
					}
					c, ok := g.LookupCardForEffect(dead)
					if !ok {
						return nil
					}
					return effects.ShuffleLibrary{Player: c.Owner}.Apply(ctx)
				}),
		},
	})
}
