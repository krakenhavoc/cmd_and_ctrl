package aiseat_test

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// swingSweepResult is what the active seat did on its turn, as
// "<step>: <label>", and the lowest life each opponent showed.
type swingSweepResult struct {
	moves []string
	life  []int
}

// index is the first move holding s, -1 when none does.
func (r swingSweepResult) index(s string) int {
	return slices.IndexFunc(r.moves, func(m string) bool { return strings.Contains(m, s) })
}

// swingSweepTurn plays one turn of a four-seat board through the real
// runner and engine, a bot in every seat. The board is
// judged-d3615cc7-748-s3's: the active seat holds Damnation, has Syr
// Konrad and Pitiless Plunderer, and faces Avenger of Zendikar and six
// Plants, with more creatures added so that Damnation is the clear pick at
// 20 life; the next seat is open. extra is more cards in its hand.
func swingSweepTurn(t *testing.T, on bool, extra ...game.Card) swingSweepResult {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.SwingBeforeSweep = on
	g := newRoom(t, 4, 8117).Game
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	advanceToStep(t, g, game.StepPrecombatMain)
	first := g.Turn.ActiveSeat
	at := func(n int) *game.Player { return g.Seats[(first+n)%4] }
	me := at(0)
	card := func(p *game.Player, name, typeLine, cost, oracle string, pt ...int) game.Card {
		c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle,
			Owner: p.ID, Controller: p.ID, KnownBy: map[uuid.UUID]bool{p.ID: true}}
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
		put := func(c game.Card, tapped bool) {
			c.Tapped = tapped
			for _, s := range g.Seats {
				c.KnownBy[s.ID] = true // face up: every seat sees it
			}
			g.Battlefield.PushTop(c)
		}
		for range 5 {
			put(card(me, "Swamp", "Basic Land — Swamp", "", ""), false)
		}
		put(card(me, "Syr Konrad, the Grim", "Legendary Creature — Human Knight", "{3}{B}{B}", "14c3ff84-1e82-4606-a433-869fc52cc382", 5, 4), false)
		put(card(me, "Pitiless Plunderer", "Creature — Human Pirate", "{3}{B}", "a784481f-eccb-4112-bb38-04a659319660", 1, 4), false)
		put(card(at(2), "Avenger of Zendikar", "Creature — Elemental", "{5}{G}{G}", "4ba5b3f6-503b-43e6-b66e-4f8c55cffed7", 5, 5), true)
		for range 6 {
			put(card(at(2), "Plant", "Token Creature — Plant", "", "", 1, 2), true)
		}
		put(card(at(2), "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid", "{3}{G}{U}", "0715e860-3b3b-4331-9718-207973e94fee", 3, 3), false)
		for _, n := range []int{2, 3} {
			for range 3 {
				put(card(at(n), "Vastwood Gorger", "Creature — Wurm", "{5}{G}", "", 5, 6), false)
			}
		}
		me.Life = 20
		me.Hand.PushTop(card(me, "Swamp", "Basic Land — Swamp", "", ""))
		me.Hand.PushTop(card(me, "Damnation", "Sorcery", "{2}{B}{B}", "d57a8f0b-7989-4db5-8756-6f2690097252"))
		for _, c := range extra {
			c.InstanceID, c.Owner, c.Controller, c.KnownBy = uuid.New(), me.ID, me.ID, map[uuid.UUID]bool{me.ID: true}
			me.Hand.PushTop(c)
		}
	})
	g.BumpLayerVersionForTest()
	turn := g.Turn.Seq

	room := ws.NewRoom(g, testLogger(), "")
	var mu sync.Mutex
	var res swingSweepResult
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for _, s := range g.Seats {
		c := aiseat.Config{}
		if s.ID == me.ID {
			c.Observer = aiseat.ObserverFunc(func(e aiseat.DecisionEvent) {
				if e.Applied && e.Label != "Pass priority" && e.Input.View.Turn.Seq == turn {
					mu.Lock()
					res.moves = append(res.moves, e.Input.View.Turn.Step+": "+e.Label)
					mu.Unlock()
				}
			})
		}
		startBot(t, ctx, room, s.ID, heuristic.NewWithConfig(cfg), c, nil, testLogger())
	}
	waitFor(t, "the turn to end", func() bool {
		return room.ViewFor(me.ID.String()).Turn.Seq > turn
	})
	for i := 1; i < 4; i++ {
		id := at(i).ID.String()
		for _, s := range room.ViewFor(me.ID.String()).Seats {
			if s.ID == id {
				res.life = append(res.life, s.Life)
			}
		}
	}
	mu.Lock()
	defer mu.Unlock()
	res.moves = slices.Clone(res.moves)
	return res
}

// #8117: Damnation waits, both creatures it removes attack the open seat,
// and Damnation follows in the second main phase, with Syr Konrad there to
// see the deaths. Other spells in hand don't take its mana.
func TestARunnerSwingsAndThenSweeps(t *testing.T) {
	hands := map[string][]game.Card{
		"Damnation alone": nil,
		"other spells": {
			{Name: "Bloodghast", TypeLine: "Creature — Vampire Spirit", ManaCost: "{B}{B}", OracleID: "e97f9c2b-b41e-4f36-9245-77c0ac125647", Power: 2, Toughness: 1},
			{Name: "Mimic Vat", TypeLine: "Artifact", ManaCost: "{3}", OracleID: "6ebdc9f3-6b23-4716-8011-48f00d7e30c8"},
		},
	}
	for name, hand := range hands {
		t.Run(name, func(t *testing.T) {
			on := swingSweepTurn(t, true, hand...)
			t.Logf("on: %q life %v", on.moves, on.life)
			attack, sweep := on.index("with Syr Konrad"), on.index("Cast Damnation")
			if attack < 0 || sweep < attack || !strings.HasPrefix(on.moves[sweep], "postcombat_main") {
				t.Errorf("made %q, want the attack and then Damnation in the second main phase", on.moves)
			}
			off := swingSweepTurn(t, false, hand...)
			t.Logf("off: %q life %v", off.moves, off.life)
			if i := off.index("Cast Damnation"); i < 0 || !strings.HasPrefix(off.moves[i], "precombat_main") {
				t.Errorf("switch off made %q; this board no longer shows the difference", off.moves)
			}
			// The next seat, open, takes the six more.
			if on.life[0] != off.life[0]-6 {
				t.Errorf("the open seat is on %d, want 6 less than the %d without the attack", on.life[0], off.life[0])
			}
		})
	}
}
