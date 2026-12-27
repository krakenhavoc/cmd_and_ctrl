package aiseat_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// #8223 through the real server view and enumerator: Soulherder's end-step
// trigger has only a Hangarback Walker with three +1/+1 counters to take,
// and the bot declines the "you may" instead of blinking it into a 0/0.
func TestARunnerDeclinesAFlickerAtALoss(t *testing.T) {
	for _, on := range []bool{true, false} {
		cfg := heuristic.DefaultConfig()
		cfg.DeclineOwnFlicker = on
		if kept := soulherderEndStep(t, cfg); kept != on {
			t.Errorf("DeclineOwnFlicker %v: the Walker kept its counters: %v, want %v", on, kept, on)
		}
	}
}

// Brago's combat damage trigger may take no target at all, so the bot leaves
// a Hangarback Walker with counters out of it.
func TestARunnerLeavesCountersOutOfBragosFlicker(t *testing.T) {
	for _, on := range []bool{true, false} {
		cfg := heuristic.DefaultConfig()
		cfg.OwnFlickerChargesLoss = on
		if kept := walkerKeepsCounters(t, cfg, "Brago, King Eternal", "Legendary Creature — Spirit Noble", "{2}{W}{U}", "fcb0c7db-bd07-4c25-b7f8-b6c207e4f6be", 2, 4); kept != on {
			t.Errorf("OwnFlickerChargesLoss %v: the Walker kept its counters: %v, want %v", on, kept, on)
		}
	}
}

func soulherderEndStep(t *testing.T, cfg heuristic.Config) (kept bool) {
	t.Helper()
	return walkerKeepsCounters(t, cfg, "Soulherder", "Creature — Spirit", "{1}{W}{U}", "92019547-f6db-4ea6-8356-d0a90ace5662", 1, 1)
}

// walkerKeepsCounters plays one turn of a bot whose board is the named
// creature and a Hangarback Walker with three +1/+1 counters.
func walkerKeepsCounters(t *testing.T, cfg heuristic.Config, name, typeLine, cost, oracle string, p, tough int) (kept bool) {
	t.Helper()
	g := newSettledTable(t, 8223)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	walker := uuid.New()
	card := func(id uuid.UUID, name, typeLine, cost, oracle string, p, tough int) game.Card {
		return game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle, Power: p, Toughness: tough,
			Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}}
	}
	g.WithWriteLock(func() {
		g.Battlefield.Cards = nil
		for _, s := range g.Seats {
			s.Hand.Cards = nil
			s.Command.Cards = nil
		}
		g.Battlefield.PushTop(card(uuid.New(), name, typeLine, cost, oracle, p, tough))
		w := card(walker, "Hangarback Walker", "Artifact Creature — Construct", "{X}{X}", "dde55256-5259-44e7-a267-fca45a7f0d04", 0, 0)
		w.Counters = map[string]int{game.CounterPlusOne: 3}
		g.Battlefield.PushTop(w)
	})
	g.BumpLayerVersionForTest()
	turn := g.Turn.Seq

	room := ws.NewRoom(g, testLogger(), "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for _, s := range g.Seats {
		startBot(t, ctx, room, s.ID, heuristic.NewWithConfig(cfg), aiseat.Config{}, nil, testLogger())
	}
	waitFor(t, "the turn to end", func() bool {
		return room.ViewFor(me.ID.String()).Turn.Seq > turn
	})
	for _, c := range room.ViewFor(me.ID.String()).Battlefield.Cards {
		if c.InstanceID == walker.String() && c.Counters[game.CounterPlusOne] >= 3 {
			return true
		}
	}
	return false
}
