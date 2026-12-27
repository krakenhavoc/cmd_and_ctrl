package aiseat_test

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// life_save_rows_test.go plays #9177 (heuristic/life_save_rows.go) through
// the real runner and engine.

// foodsUnderAttack plays one combat of two bots. The active one swings two
// 5/6 Wurms at the other, on life with three Foods, six Forests and
// blockers 1/1 creatures. It returns the steps of the combat in which the
// defender ate a Food, and the life the combat left it on. (With idle mana it
// may eat more in the end step, which is not this rule's.)
func foodsUnderAttack(t *testing.T, on bool, life, blockers int) (eaten []string, left int) {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.LifeRowsSaveFromLethal = on
	g := newRoom(t, 2, 9177).Game
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	advanceToStep(t, g, game.StepPrecombatMain)
	foe, me := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	g.WithWriteLock(func() {
		g.Battlefield.Cards = nil
		put := func(p *game.Player, c game.Card) {
			c.InstanceID, c.Owner, c.Controller = uuid.New(), p.ID, p.ID
			c.KnownBy = map[uuid.UUID]bool{foe.ID: true, me.ID: true}
			g.Battlefield.PushTop(c)
		}
		for _, s := range g.Seats {
			s.Hand.Cards, s.Command.Cards = nil, nil
		}
		for range 2 {
			put(foe, game.Card{Name: "Vastwood Gorger", TypeLine: "Creature — Wurm", ManaCost: "{5}{G}", Power: 5, Toughness: 6})
		}
		for range 6 {
			put(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
		}
		for range 3 {
			put(me, effects.FoodToken())
		}
		for range blockers {
			put(me, game.Card{Name: "Elf", TypeLine: "Creature — Elf", ManaCost: "{G}", Power: 1, Toughness: 1})
		}
		me.Life = life
	})
	g.BumpLayerVersionForTest()
	turn := g.Turn.Seq

	room := ws.NewRoom(g, testLogger(), "")
	var mu sync.Mutex
	late := 0
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for _, s := range g.Seats {
		c := aiseat.Config{}
		if s.ID == me.ID {
			c.Observer = aiseat.ObserverFunc(func(e aiseat.DecisionEvent) {
				if v := e.Input.View; e.Applied && v.Turn.Seq == turn && len(e.Label) > 5 && e.Label[:5] == "Food:" {
					mu.Lock()
					if v.Turn.Step == "end" {
						late++
					} else {
						eaten = append(eaten, v.Turn.Step)
					}
					mu.Unlock()
				}
			})
		}
		startBot(t, ctx, room, s.ID, heuristic.NewWithConfig(cfg), c, nil, testLogger())
	}
	lifeNow := func() int {
		for _, s := range room.ViewFor(me.ID.String()).Seats {
			if s.ID == me.ID.String() {
				return s.Life
			}
		}
		return 0
	}
	waitFor(t, "the turn to end", func() bool {
		return room.ViewFor(me.ID.String()).Turn.Seq > turn || lifeNow() <= 0
	})
	mu.Lock()
	defer mu.Unlock()
	return append([]string(nil), eaten...), lifeNow() - 3*late
}

// Ten damage at 9 life with no blocker: one Food, before blocks. At 6 life
// it takes two, and at 1 life all three are not enough, so none is eaten. With
// a blocker the bot waits for its block, and one Wurm is left.
func TestARunnerEatsTheFoodsThatSaveIt(t *testing.T) {
	for _, tc := range []struct {
		name           string
		on             bool
		life, blockers int
		foods, left    int
		step           string
	}{
		{"off", false, 9, 0, 0, -1, ""},
		{"one is enough", true, 9, 0, 1, 2, "declare_attackers"},
		{"two are needed", true, 6, 0, 2, 2, "declare_attackers"},
		{"three are not enough", true, 1, 0, 0, -9, ""},
		{"after the block", true, 4, 1, 1, 2, "declare_blockers"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			eaten, left := foodsUnderAttack(t, tc.on, tc.life, tc.blockers)
			if len(eaten) != tc.foods || left != tc.left {
				t.Fatalf("ate %v and ended on %d; want %d Foods and %d", eaten, left, tc.foods, tc.left)
			}
			for _, s := range eaten {
				if s != tc.step {
					t.Errorf("ate in %v, want %s", eaten, tc.step)
				}
			}
		})
	}
}
