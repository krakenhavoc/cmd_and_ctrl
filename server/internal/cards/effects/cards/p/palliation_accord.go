package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Palliation Accord — Enchantment {3}{W}{U} (Dissension, S82 gap batch d073,
// #5598):
//
//	"Whenever a creature an opponent controls becomes tapped, put a
//	 palliation counter on this enchantment.
//	 Remove a palliation counter from this enchantment: Prevent the next 1
//	 damage that would be dealt to you this turn."
//
// A creature becomes tapped when it is tapped for any reason, attacking
// included (a vigilance attacker does not): Royal Decree's reading, narrowed to
// a creature controlled by an opponent of the enchantment's controller. Each
// removed counter is its own ability and its own shield (CR 615.7), so three
// counters give three separate 1-damage preventions.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b3eb4527-dd8b-4aff-922a-7a4bff72f6be",
		Name:         "Palliation Accord",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventTapCard, game.EventAttack},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := g.LookupCardForEffect(ev.CardID)
				if !ok || !effects.OnBattlefield(g, ev.CardID) || !c.IsCreature() || !g.IsOpponent(source.Controller, c.Controller) {
					return false
				}
				return ev.Kind == game.EventTapCard || c.Tapped
			},
			Key:    "Palliation Accord — put a palliation counter on it",
			Effect: effects.Do(effects.CounterOnThis{Kind: "palliation", N: 1}),
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "Remove a palliation counter from this enchantment: Prevent the next 1 damage that would be dealt to you this turn.",
			Purpose: game.Purpose{Answers: game.AnswerPrevent, PreventsOnlyDamageToYou: true},
			Cost:    effects.RemoveCountersFromThis("palliation", 1),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.PreventNextDamage{Target: ctx.Controller(), Amount: 1, Label: "Palliation Accord: prevent the next 1 damage"}.Apply(ctx)
			},
		}},
	})
}
