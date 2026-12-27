package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// All Will Be One — Enchantment {3}{R}{R} (EDHREC rank 1401):
//
//	"Whenever you put one or more counters on a permanent or player,
//	 this enchantment deals that much damage to target opponent,
//	 creature an opponent controls, or planeswalker an opponent
//	 controls."
//
// The counters deck's damage engine: every +1/+1 counter is a ping
// and a Cathars' Crusade trigger is a Pyroclasm. The condition reads
// the counter-placement event and works out, from the event log,
// how many counters landed (the event carries only the new total), and
// takes who put them there off the event (B12CountersPlacedByYou).
//
// The engine emits one event per kind of counter and per damage source, so
// the ability waits for the batch to settle (ThatManyCounters, CR 603.2c):
// one trigger for each permanent or player, for all the counters put on it
// at the same time. Proliferating a permanent with two kinds is one trigger
// for 2, and two creatures with infect connecting with one player are one
// trigger for all the poison, as the card's ruling says. The target clause
// is the printed one: an opponent, or a creature or planeswalker one
// controls.
//
// "Or player" (#3172): counters put on a player (poison, energy, rad)
// emit EventPlayerCounterPlaced, whose Amount is the delta that landed
// and whose Actor is the placer, which every placement names since
// #3942. A removal (negative delta) is not a placement.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "477374dc-042c-48f7-9ebe-99c15d8ae04f",
		Name:         "All Will Be One",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventCounterPlaced, game.EventPlayerCounterPlaced},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, ok := awboCountersPlacedByYou(ev, source, g)
				return ok
			},
			AtBatchEnd: effects.ThatManyCounters(),
			Targets:    effects.B12TargetOpponentOrTheirCreatureOrPlaneswalker(),
			Key:        "All Will Be One — that much damage",
			// The settled event's Amount is the total.
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
				item := game.NewTriggeredItem(source, "All Will Be One — that much damage")
				item.Params.Amount = ev.Amount
				return item
			},
			Effect: effects.DealAmountFromParamsToFirstTarget,
		}},
	})
}

// awboCountersPlacedByYou is All Will Be One's condition: counters put
// on a permanent (b12CountersPlacedByYou) or on a player. Both halves
// read the placer off the event.
func awboCountersPlacedByYou(ev game.Event, source *game.Card, g *game.Game) (int, bool) {
	if ev.Kind != game.EventPlayerCounterPlaced {
		return effects.B12CountersPlacedByYou(ev, source, g)
	}
	if ev.Amount <= 0 || ev.Actor == uuid.Nil || ev.Actor != source.Controller {
		return 0, false
	}
	return ev.Amount, true
}
