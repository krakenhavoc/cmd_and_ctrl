package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Boldwyr Heavyweights — Creature — Giant Warrior {2}{R}{R}, 8/8 (Morningtide,
// #5592):
//
//	"Trample
//	 When this creature enters, each opponent may search their library for a
//	 creature card and put it onto the battlefield. Then each player who
//	 searched their library this way shuffles."
//
// Old-Growth Dryads' per-opponent search in turn order, each search that
// opponent's own "may" for one creature card that enters under their control,
// and only a player who searched shuffles (a declined search shuffles nothing).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6fb45c80-0b6a-4283-a8e6-185b8e4bc756",
		Name:            "Boldwyr Heavyweights",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Boldwyr Heavyweights — each opponent may search their library for a creature card and put it onto the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, opp := range effects.OpponentsInTurnOrder(g, item.Controller) {
						if err := (effects.SearchLibrary{
							Player:    opp,
							Predicate: effects.IsCreatureCard,
							Dest:      game.ZoneBattlefield,
							Limit:     1,
							Optional:  true,
							Shuffle:   true,
							Reason:    "Boldwyr Heavyweights — a creature card onto the battlefield",
						}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
