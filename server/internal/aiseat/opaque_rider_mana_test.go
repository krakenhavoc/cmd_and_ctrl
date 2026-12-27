package aiseat_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// #8121, after seed 10010503, through the real server view, enumerator and
// auto-tapper: five lands, Hourglass of the Lost {2}{W} and Aethersphere
// Harvester {3}. The Hourglass's own {W} is the only way to six mana, and
// auto-pay never plans it, so no plan may hold both.
func TestARunnerNeverPlansOnManaAutoPaySkips(t *testing.T) {
	for _, on := range []bool{true, false} {
		cfg := heuristic.DefaultConfig()
		cfg.DropOpaqueRiderMana = on
		casts, plannedBoth := hourglassTurn(t, cfg)
		t.Logf("DropOpaqueRiderMana %v: cast %v", on, casts)
		if plannedBoth == on {
			t.Errorf("DropOpaqueRiderMana %v: a plan held Hourglass and Harvester: %v", on, plannedBoth)
		}
		if len(casts) == 0 {
			t.Errorf("DropOpaqueRiderMana %v: the bot cast nothing", on)
		}
	}
}

func hourglassTurn(t *testing.T, cfg heuristic.Config) (casts []string, plannedBoth bool) {
	t.Helper()
	const hourglass, harvester = "Hourglass of the Lost", "Aethersphere Harvester"
	g := newSettledTable(t, 8121)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	card := func(name, typeLine, cost, oracle string) game.Card {
		return game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle,
			Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}}
	}
	g.WithWriteLock(func() {
		g.Battlefield.Cards = nil
		for _, s := range g.Seats {
			s.Hand.Cards = nil
			s.Command.Cards = nil
		}
		for _, name := range []string{"Island", "Mountain", "Plains", "Plains", "Island"} {
			g.Battlefield.PushTop(card(name, "Basic Land — "+name, "", ""))
		}
		me.Hand.PushTop(card(hourglass, "Artifact", "{2}{W}", "bf89bd6d-aa6c-4fd8-9278-151529ab0e62"))
		h := card(harvester, "Artifact — Vehicle", "{3}", "7b3e74ad-0179-480b-871c-9e3bc30a43ff")
		h.Power, h.Toughness = 3, 5
		me.Hand.PushTop(h)
	})
	g.BumpLayerVersionForTest()
	turn := g.Turn.Seq

	room := ws.NewRoom(g, testLogger(), "")
	log, plans := &castLog{}, &castLog{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for _, s := range g.Seats {
		c := aiseat.Config{}
		if s.ID == me.ID {
			c.Observer = aiseat.ObserverFunc(func(e aiseat.DecisionEvent) {
				if e.Input.View.Turn.Seq != turn {
					return
				}
				if e.Applied && strings.HasPrefix(e.Label, "Cast ") {
					log.mu.Lock()
					log.casts = append(log.casts, e.Label)
					log.mu.Unlock()
				}
				var plan []string
				for _, m := range e.Trace.Plan {
					plan = append(plan, m.Label)
				}
				plans.mu.Lock()
				plans.casts = append(plans.casts, strings.Join(plan, " → "))
				plans.mu.Unlock()
			})
		}
		startBot(t, ctx, room, s.ID, heuristic.NewWithConfig(cfg), c, nil, testLogger())
	}
	waitFor(t, "the turn to end", func() bool {
		return room.ViewFor(me.ID.String()).Turn.Seq > turn
	})
	return log.all(), slices.ContainsFunc(plans.all(), func(p string) bool {
		return strings.Contains(p, hourglass) && strings.Contains(p, harvester)
	})
}
