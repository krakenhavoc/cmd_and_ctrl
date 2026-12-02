package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lost Auramancers — Creature — Human Wizard {2}{W}{W}, 3/3 (Future Sight, S82,
// #5594):
//
//	"Vanishing 3
//	 When this creature dies, if it had no time counters on it, you may search
//	 your library for an enchantment card, put it onto the battlefield, then
//	 shuffle."
//
// Vanishing is the shared three-part keyword (Waning Wurm's). The dies trigger
// reads the time counters the creature last had (CR 603.10a, the last-known
// counters), an intervening "if" checked when it dies and again as the trigger
// resolves (CR 603.4): a Lost Auramancers killed with counters still on it gets
// nothing, one sacrificed to its last counter's removal does.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9adf1568-248a-4a41-807e-2d7bc6f4f84d",
		Name:         "Lost Auramancers",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.Cmdr2B17VanishingEntry(3)},
		Triggered: append(effects.Cmdr2B17VanishingTriggers(), effects.Optional(
			effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.ThisDied(ev, source, game.Characteristic{}, g) && g.LastKnownCountersForEffect(ev.CardID)[game.CounterTime] == 0
			}, "Lost Auramancers — search your library for an enchantment card and put it onto the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					if g.LastKnownCountersForEffect(item.SourceCardID)[game.CounterTime] > 0 {
						return nil
					}
					return effects.SearchLibrary{
						Player:    item.Controller,
						Predicate: func(c game.Card) bool { return c.IsEnchantment() },
						Dest:      game.ZoneBattlefield,
						Limit:     1,
						Shuffle:   true,
						Reason:    "Lost Auramancers — an enchantment card",
					}.Apply(effects.NewContext(g, item))
				}),
			"Lost Auramancers — search your library for an enchantment card?")),
	})
}
