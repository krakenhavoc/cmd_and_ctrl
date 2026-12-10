package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Champions of Tyr — Creature — Angel Knight {2}{W}{W}, 4/3 (Alchemy
// Horizons: Baldur's Gate, S82 GAP9 h026, seam S9-15, #6479):
//
//	"Flying
//	 Double team
//	 When this creature enters, you get a one-time boon with "When you cast
//	 a creature spell, that creature enters the battlefield with your
//	 choice of a +1/+1 counter, a flying counter, or a lifelink counter on
//	 it.""
//
// Double team is the shared keyword (S7-13). The boon is an
// EmblemSpec{Boon: true} with one cast trigger, gone as it triggers. Its
// trigger marks the creature spell on the stack, while it is still that
// object, with a choice mark (game.PromisedCounter.Choose, S9-15): as the
// permanent enters, its controller chooses one of the three kinds, as for
// every "enters with your choice of counters" clause, and that counter is put
// on it (a counter doubler applies). A spell countered in response, or a
// copy, gets nothing (CR 400.7, 707.10).
//
// No simplification.
func init() {
	const label = "Champions of Tyr boon — that creature enters with your choice of a +1/+1 counter, a flying counter, or a lifelink counter on it"
	boon := effects.On(game.EventCast, effects.YouCast(effects.Creature()), label, func(g *game.Game, item *game.StackItem) error {
		g.MarkSpellEntersWithCountersForEffect(item.Params.Object, game.PromisedCounter{
			Count:      1,
			Choose:     game.CounterPlusOne + "|" + game.CounterFlying + "|" + game.CounterLifelink,
			Source:     item.SourceCardID,
			SourceName: "Champions of Tyr",
		})
		return nil
	})
	boon.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	effects.Register(effects.Spec{
		OracleID:        "628c2561-8464-49b1-bdaf-5d19f639bbd3",
		Name:            "Champions of Tyr",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", game.KeywordDoubleTeam},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Champions of Tyr — you get a one-time boon",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateEmblem{}.Apply(effects.NewContext(g, item))
				}),
		},
		Emblem: &effects.EmblemSpec{
			Label:     "Champions of Tyr boon",
			Text:      "When you cast a creature spell, that creature enters the battlefield with your choice of a +1/+1 counter, a flying counter, or a lifelink counter on it.",
			Boon:      true,
			Triggered: []game.TriggeredAbility{boon},
		},
	})
}
