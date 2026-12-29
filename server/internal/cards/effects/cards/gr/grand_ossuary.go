package cardsgr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grand Ossuary — Plane — Ravnica (Planechase, S82 seam S8-08, #6479):
//
//	"Whenever a creature dies, its controller distributes a number of +1/+1
//	 counters equal to its power among any number of target creatures they
//	 control.
//	 Whenever chaos ensues, each player exiles all creatures they control and
//	 creates X 1/1 green Saproling creature tokens, where X is the total power
//	 of the creatures they exiled this way. Then planeswalk."
//
// A plane (ADR 0216 slice 4). The death trigger watches every player's
// creature. The planar controller controls it, but the dead creature's last
// controller (CR 603.10a) chooses the targets among the creatures THEY
// control and divides the counters as it goes on the stack (OfThatPlayersChoice
// with TheyControl, a divided clause: CR 603.3d, 601.2d), the legal set judged
// for the planar controller (CR 115.1). The number is the creature's power as
// it last existed, counters included (DivideTriggerObjectPower, CR 608.2h), and
// each target still legal as it resolves gets its share (CR 608.2b).
//
// The chaos ability exiles every creature at once (ExileAllMatching); its tail
// is told what really reached exile, so a creature's power is read as it last
// existed under the controller it had then (a commander that goes to the
// command zone instead was not exiled this way). Each player still in the
// game, in turn order from the active player, creates that many Saprolings
// (a total below zero is zero, CR 107.1b), and then the planar controller
// planeswalks (CR 701.31).
//
// No simplification.
const grandOssuaryName = "Grand Ossuary"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "fb9651f5-1aec-4812-a044-3c1b60e6651f",
		Name:         grandOssuaryName,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepExile}},
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.Targeting(
				effects.On(game.EventLTB, effects.AnyCreatureDied, grandOssuaryName+" — its controller distributes +1/+1 counters equal to its power among any number of target creatures they control",
					func(g *game.Game, item *game.StackItem) error {
						return effects.PutDividedCounters(effects.NewContext(g, item), game.CounterPlusOne)
					}),
				effects.TheyControl(effects.OfThatPlayersChoice(
					effects.TargetCreature("any number of target creatures they control").WithCount(0, 0).Dividing(effects.DivideBy(effects.DivideTriggerObjectPower)))))),
			effects.TriggerWithSweep(effects.WheneverChaosEnsues(grandOssuaryName+" — each player exiles all creatures they control and creates a Saproling for each power exiled; then planeswalk",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.ExileAllMatching{Match: effects.Creature(), ThenTail: ctx.ItemTail(grandOssuaryExiled)}.Apply(ctx)
				}), game.Sweep{Matches: game.SweepCreatures, How: game.SweepExile}),
		},
	})
}

// grandOssuaryExiled totals the exiled power per player and starts the
// Saprolings. An on-disk key.
var grandOssuaryExiled = effects.MassTail("mass/grand-ossuary-exiled", func(ctx *effects.Context, swept []game.Card, _ int) error {
	power := map[uuid.UUID]int{}
	for _, c := range swept {
		power[c.Controller] += c.PowerForComparison()
	}
	players := effects.ApnapPlayers(ctx.Game)
	totals := make([]int, len(players))
	for i, p := range players {
		totals[i] = max(power[p], 0)
	}
	return grandOssuaryStep(ctx, players, totals)
})

// grandOssuaryStep makes the next player's Saprolings, or, with every
// player done, planeswalks.
func grandOssuaryStep(ctx *effects.Context, players []uuid.UUID, totals []int) error {
	g := ctx.Game
	for len(players) > 0 && len(totals) > 0 && totals[0] <= 0 {
		players, totals = players[1:], totals[1:]
	}
	if len(players) == 0 || len(totals) == 0 {
		return g.PlaneswalkForEffect(ctx.Controller())
	}
	then := ctx.ItemTail(grandOssuarySaprolingsMade)
	then.Carry = append([]uuid.UUID(nil), players[1:]...)
	then.Nums = append([]int(nil), totals[1:]...)
	return g.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: players[0],
		Source:     ctx.Source(),
		Groups: []game.TokenGroup{{
			Template: ctx.TextToken(effects.TokenCard("1/1 green Saproling")),
			Count:    totals[0],
		}},
	}, then)
}

// grandOssuarySaprolingsMade continues once a player's Saprolings have
// settled. An on-disk key, registered in init: the step that names it is
// the one it runs.
var grandOssuarySaprolingsMade game.TailRef

func init() {
	grandOssuarySaprolingsMade = effects.CardTail("grand-ossuary/saprolings-made", func(ctx *effects.Context, o game.TailOutcome) error {
		return grandOssuaryStep(ctx, o.Tail.Carry, o.Tail.Nums)
	})
}
