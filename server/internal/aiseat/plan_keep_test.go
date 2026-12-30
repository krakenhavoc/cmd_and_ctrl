package aiseat_test

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/decisionlog"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// #8821, seed 12810301 (lcc-veloci-ramp-tor, own turn 9), through the real
// runner, enumerator and auto-tapper: three Forests, two Mountains, two
// Plains, and a plan of Kinjalli's Sunwing, then Wayta. Sunwing was paid
// with both Mountains, because the reserve kept a held Courageous
// Resolve's {2}{W}, and Wayta's {R} was gone.
func TestARunnerPaysAPlansFirstCastSoTheNextStaysCastable(t *testing.T) {
	const sunwing, wayta = "Cast Kinjalli's Sunwing", "Cast Wayta, Trainer Prodigy"
	on := heuristic.DefaultConfig()
	got := planKeepTurn(t, on)
	i, j := slices.Index(got, sunwing), slices.Index(got, wayta)
	if i < 0 || j < i {
		t.Errorf("the bot cast %v, want Kinjalli's Sunwing and then Wayta", got)
	}
	// tap105 (#9973): with PlanCastKeepsNext off, the reserve is the held
	// Courageous Resolve's, and the auto-tapper's held-card judge now
	// breaks the tie between its splits by what a held card could pay
	// with the locked sources too: a Mountain stays for Wayta's {R}.
	// Before it, the bot cast Sunwing and never Wayta here.
	off := on
	off.PlanCastKeepsNext = false
	got = planKeepTurn(t, off)
	if i, j := slices.Index(got, sunwing), slices.Index(got, wayta); i < 0 || j < i {
		t.Errorf("with PlanCastKeepsNext off the bot cast %v, want Kinjalli's Sunwing and then Wayta", got)
	}
}

// castLog keeps the casts one seat made.
type castLog struct {
	mu     sync.Mutex
	casts  []string
	events []aiseat.DecisionEvent
}

func (c *castLog) all() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.casts)
}

// planKeepTurn plays the board out with a bot in every seat and returns
// the active seat's casts of that turn.
func planKeepTurn(t *testing.T, cfg heuristic.Config) []string {
	t.Helper()
	var out []string
	for _, e := range planKeepCasts(t, cfg) {
		out = append(out, e.Label)
	}
	return out
}

// planKeepCasts is planKeepTurn's casts as the runner reported them.
func planKeepCasts(t *testing.T, cfg heuristic.Config) []aiseat.DecisionEvent {
	t.Helper()
	g := newSettledTable(t, 8821)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	card := func(name, typeLine, cost, oracle string, pt ...int) game.Card {
		c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle,
			Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}}
		if len(pt) == 2 {
			c.Power, c.Toughness = pt[0], pt[1]
		}
		return c
	}
	g.WithWriteLock(func() {
		g.Battlefield.Cards = nil
		for _, s := range g.Seats {
			s.Hand.Cards = nil
			s.Command.Cards = nil
		}
		for _, name := range []string{"Forest", "Plains", "Forest", "Mountain", "Plains", "Mountain", "Forest"} {
			g.Battlefield.PushTop(card(name, "Basic Land — "+name, "", ""))
		}
		commander := card("Pantlaza, Sun-Favored", "Legendary Creature — Dinosaur", "{2}{R}{G}{W}", "b828ba28-e98d-498b-9ab4-d4aa7143e407", 4, 4)
		commander.IsCommander = true
		me.Command.PushTop(commander)
		me.CommanderCasts[commander.InstanceID] = 1 // taxed out of this turn
		me.Hand.PushTop(card("Wayta, Trainer Prodigy", "Legendary Creature — Human Warrior", "{R}{G}{W}", "e507df33-d150-4b21-8ddb-90799f412dd8", 1, 5))
		me.Hand.PushTop(card("Mavren Fein, Dusk Apostle", "Legendary Creature — Vampire Cleric", "{2}{W}", "1b94a11b-21b0-4465-a520-69608f022fb4", 2, 2))
		me.Hand.PushTop(card("Temple Bell", "Artifact", "{3}", "fc8032e9-c83a-4cf9-92e1-b1d2d9642695"))
		me.Hand.PushTop(card("Courageous Resolve", "Instant", "{2}{W}", "3f7452aa-b075-47d9-b61f-061d61c7d1b4"))
		me.Hand.PushTop(card("Kinjalli's Sunwing", "Creature — Dinosaur", "{2}{W}", "b9243163-b726-432e-830f-86132aa7f34a", 2, 3))
	})
	g.BumpLayerVersionForTest()
	turn := g.Turn.Seq

	room := ws.NewRoom(g, testLogger(), "")
	log := &castLog{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for _, s := range g.Seats {
		c := aiseat.Config{}
		if s.ID == me.ID {
			c.Observer = aiseat.ObserverFunc(func(e aiseat.DecisionEvent) {
				if e.Applied && strings.HasPrefix(e.Label, "Cast ") && e.Input.View.Turn.Seq == turn {
					log.mu.Lock()
					log.casts = append(log.casts, e.Label)
					log.events = append(log.events, e)
					log.mu.Unlock()
				}
			})
		}
		startBot(t, ctx, room, s.ID, heuristic.NewWithConfig(cfg), c, nil, testLogger())
	}
	waitFor(t, "the turn to end", func() bool {
		return room.ViewFor(me.ID.String()).Turn.Seq > turn
	})
	log.mu.Lock()
	defer log.mu.Unlock()
	return slices.Clone(log.events)
}

// #10149: the event names the params the runner dispatched, and the
// decision log keeps them when they are not the listed move's. The plan's
// first cast, Kinjalli's Sunwing, is re-paid with the decision's
// KeepPrices (#8821), so its locks are chosen again after the decision;
// the log read them off the move list, from before the re-pay.
// Config.ReserveKeepsHeldCard (#9978, #10000) is off: with it the mana
// keep already locks sources that pay Wayta, so nothing is re-paid and
// the board would not exercise the log.
func TestTheDecisionLogKeepsTheLocksOfARepaidCast(t *testing.T) {
	type params struct {
		Locked []string `json:"locked_sources"`
	}
	repaid := false
	cfg := heuristic.DefaultConfig()
	cfg.ReserveKeepsHeldCard = false
	for _, e := range planKeepCasts(t, cfg) {
		listed := e.Input.Moves[e.Index].Params
		rec := decisionlog.FromEvent(e, decisionlog.ModeAll)
		if bytes.Equal(listed, e.Params) {
			if rec.Final.Params != nil {
				t.Errorf("%s: final.params = %s, want none for the listed move's params", e.Label, rec.Final.Params)
			}
			continue
		}
		repaid = true
		if !bytes.Equal(rec.Final.Params, e.Params) {
			t.Errorf("%s: final.params = %s, want the dispatched %s", e.Label, rec.Final.Params, e.Params)
		}
		var p params
		if err := json.Unmarshal(rec.Final.Params, &p); err != nil {
			t.Fatalf("%s: final.params: %v", e.Label, err)
		}
		for _, id := range p.Locked {
			if e.Decision.KeepPrices[id] <= 0 {
				t.Errorf("%s: dispatched lock %s has no keep price (%v)", e.Label, id, e.Decision.KeepPrices)
			}
		}
	}
	if !repaid {
		t.Error("no cast was re-paid: the board no longer exercises the re-pay (#8821)")
	}
}
