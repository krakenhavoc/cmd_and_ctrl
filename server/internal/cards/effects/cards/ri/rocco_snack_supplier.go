package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rocco, Snack Supplier — Legendary Creature — Elf Druid {3}{R}{G}{W}, 5/5
// (Unknown Event playtest, gap7 f046, #6479):
//
//	"When Rocco enters, create two Food tokens.
//	 Whenever you sacrifice a Food, each opponent gains 3 life.
//	 {4}, {T}: Search your library for a creature card with mana value less
//	 than or equal to the number of times players have gained life this turn,
//	 put it onto the battlefield, then shuffle. Activate only as a sorcery."
//
// The Food sacrifice trigger is Experimental Confectioner's (B31YouSacrificedAFood).
// "Times players have gained life this turn" is the sum over every player of
// the turn tally's life-gain count: one for each positive life change
// (PlayerTurnTally.LifeGainCount), read as the ability resolves
// (CR 608.2h). The search is "up to one" with the quality named, so the
// player may find nothing (CR 701.23b), and the library is shuffled either
// way.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d3e182c0-54d1-4d06-a9f3-b6671a084a15",
		Name:         "Rocco, Snack Supplier",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Rocco, Snack Supplier — create two Food tokens", effects.Do(effects.CreateToken{Template: effects.FoodToken(), N: 2})),
			effects.On(game.EventSacrifice, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B31YouSacrificedAFood(ev, source, g)
			}, "Rocco, Snack Supplier — each opponent gains 3 life",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, opp := range ctx.Opponents() {
						if err := (effects.GainLife{Player: opp, Amount: 3}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:        "{4}, {T}: Search your library for a creature card with mana value less than or equal to the number of times players have gained life this turn, put it onto the battlefield, then shuffle. Activate only as a sorcery.",
			Cost:         effects.Plus(effects.ManaCost("{4}"), effects.TapCost()),
			SorcerySpeed: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				n := 0
				for _, seat := range g.Seats {
					n += g.TurnTallyFor(seat.ID).LifeGainCount
				}
				return effects.SearchLibrary{
					Player:    ctx.Controller(),
					Predicate: func(c game.Card) bool { return c.IsCreature() && c.ManaValue() <= n },
					Dest:      game.ZoneBattlefield,
					Limit:     1,
					Shuffle:   true,
					Reason:    "Rocco, Snack Supplier — creature card with mana value no greater than the times players gained life this turn",
				}.Apply(ctx)
			},
		}},
	})
}
