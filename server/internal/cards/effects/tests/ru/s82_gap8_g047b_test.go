package testsru

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g047b_test.go — S82 GAP8 batch g047 (#6479): Auntie Ant.

const g047AuntieOracle = "f00656a7-9684-4538-bc76-18e08c2fd465"

func TestG047AuntieAntIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(g047AuntieOracle)
	if !ok || spec.Name != "Auntie Ant, Ant Auntie" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered %v as %q, %s", ok, spec.Name, spec.Completeness)
	}
}

func TestG047AuntieAntMultiblightDistributesFourCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 3, 3)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	auntie := effectstest.CastRingCreature(t, g, "Auntie Ant, Ant Auntie", "Legendary Creature — Goblin Warlock", g047AuntieOracle, 7, 7)
	effectstest.PassPriorityAroundTable(t, g)
	for i, want := range []string{"My Bear", "My Bear", "Auntie Ant, Ant Auntie", "Auntie Ant, Ant Auntie"} {
		pick := effectstest.LatestOptionPickFor(g, me.ID)
		if pick == nil {
			t.Fatalf("pick %d is not open", i+1)
		}
		idx := -1
		for j, o := range pick.PickOptions {
			if o.Label == "Their Bear" {
				t.Fatal("an opponent's creature was offered")
			}
			if o.Label == want {
				idx = j
			}
		}
		if idx < 0 {
			t.Fatalf("pick %d offers %+v, no %q", i+1, pick.PickOptions, want)
		}
		effectstest.AnswerOptionPick(t, g, me.ID, idx)
	}
	if got := effectstest.LayeredCard(t, g, bear).Counters[game.CounterMinusOne]; got != 2 {
		t.Errorf("my Bear has %d -1/-1 counters, want 2", got)
	}
	if got := effectstest.LayeredCard(t, g, auntie).Counters[game.CounterMinusOne]; got != 2 {
		t.Errorf("Auntie Ant has %d -1/-1 counters, want 2", got)
	}
	if got := effectstest.LayeredCard(t, g, theirs).Counters[game.CounterMinusOne]; got != 0 {
		t.Errorf("their Bear has %d -1/-1 counters", got)
	}
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Error("a fifth pick was asked")
	}
}

func TestG047AuntieAntAttackRemovesCountersForInsects(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	auntie := effectstest.B27Push(g, me.ID, "Auntie Ant, Ant Auntie", "Legendary Creature — Goblin Warlock", g047AuntieOracle, "{3}{R}{R}", 7, 7, "R")
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	kept := effectstest.B12Creature(g, me.ID, "Kept Bear", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, me.ID, "Bare Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		_ = g.AddCounterForEffect(bear, game.CounterPlusOne, 2)
		_ = g.AddCounterForEffect(auntie, game.CounterMinusOne, 1)
		_ = g.AddCounterForEffect(kept, game.CounterPlusOne, 1)
	})
	effectstest.DeclareAttack(t, g, opp.ID, auntie)
	effectstest.PassPriorityAroundTable(t, g)
	asked := 0
	for asked < 5 {
		pick := effectstest.LatestOptionPickFor(g, me.ID)
		if pick == nil {
			break
		}
		asked++
		if len(pick.PickOptions) != 2 {
			t.Fatalf("question %+v, want keep or remove the one kind", pick.PickOptions)
		}
		idx := 1
		if cs := pick.PickOptions[1].Cards; len(cs) == 1 && cs[0] == kept {
			idx = 0
		}
		effectstest.AnswerOptionPick(t, g, me.ID, idx)
	}
	if asked != 3 {
		t.Fatalf("asked %d questions, want 3 (the creature with no counter is not asked)", asked)
	}
	if got := effectstest.TmtB1Count(g, me.ID, "Insect"); got != 2 {
		t.Fatalf("%d Insects, want 2", got)
	}
	if got := effectstest.LayeredCard(t, g, bear).Counters[game.CounterPlusOne]; got != 1 {
		t.Errorf("my Bear has %d +1/+1 counters, want 1", got)
	}
	if got := effectstest.LayeredCard(t, g, kept).Counters[game.CounterPlusOne]; got != 1 {
		t.Errorf("the kept Bear has %d +1/+1 counters, want 1", got)
	}
	if got := effectstest.LayeredCard(t, g, auntie).Counters[game.CounterMinusOne]; got != 0 {
		t.Errorf("Auntie Ant has %d -1/-1 counters, want 0", got)
	}
}
