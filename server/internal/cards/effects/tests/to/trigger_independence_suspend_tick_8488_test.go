package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_suspend_tick_8488_test.go — #8488: suspend's
// upkeep "remove a time counter from it" (CR 702.62a) declares a
// footprint (game.FootprintRemoveTimeCounterFromSource) for a suspended
// card with two or more time counters, so it no longer makes an upkeep
// batch ask. Taking the last counter still asks: it casts the card.

const (
	o8488MoxTantalite   = "cc319819-68f9-4c1e-8d60-25a5e3e50669"
	o8488PhyrexianArena = "ee579a32-a048-4335-b966-231ba731cdea"
)

func TestSuspendTickDeclaresARemovalFromItsCard(t *testing.T) {
	if fp := game.KeyedBodyFootprint("suspend/tick"); len(fp) != 1 || fp[0].Kind != game.FootprintRemoveTimeCounterFromSource {
		t.Fatalf("suspend's tick declares %+v, want one time counter off its card", fp)
	}
}

// o8488SuspendedMox puts a Mox Tantalite into exile under me with n time
// counters: suspended.
func o8488SuspendedMox(g *game.Game, me *game.Player, n int) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		g.Exile.Cards = append(g.Exile.Cards, game.Card{InstanceID: id, Name: "Mox Tantalite", TypeLine: "Artifact",
			OracleID: o8488MoxTantalite, Owner: me.ID, Controller: me.ID, Counters: map[string]int{game.CounterTime: n}})
	})
	return id
}

func o8488TimeCounters(g *game.Game, id uuid.UUID) int {
	n := -1
	g.ReadSnapshot(func() {
		for i := range g.Exile.Cards {
			if g.Exile.Cards[i].InstanceID == id {
				n = g.Exile.Cards[i].Counters[game.CounterTime]
			}
		}
	})
	return n
}

// A suspended Mox with three counters ticks beside Phyrexian Arena's draw
// and life loss: the same in either order.
func TestSuspendTickBesidePhyrexianArenaDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Phyrexian Arena", "Enchantment", o8488PhyrexianArena, false)
	mox := o8488SuspendedMox(g, me, 3)
	hand, life := len(me.Hand.Cards), me.Life
	effectstest.BeginUpkeep(t, g, me.ID)
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("a trigger-order prompt opened: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if n := o8488TimeCounters(g, mox); n != 2 {
		t.Errorf("the Mox has %d time counters, want 2", n)
	}
	if len(me.Hand.Cards) != hand+1 || me.Life != life-1 {
		t.Errorf("hand %d → %d and life %d → %d, want one draw and one life lost", hand, len(me.Hand.Cards), life, me.Life)
	}
}

// With one counter left the tick casts the Mox, which the check can't
// compare: it still asks.
func TestSuspendTickOfTheLastCounterStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Phyrexian Arena", "Enchantment", o8488PhyrexianArena, false)
	o8488SuspendedMox(g, me, 1)
	effectstest.BeginUpkeep(t, g, me.ID)
	if c := effectstest.TriggerOrderPrompt(g); c == nil {
		t.Fatal("the tick that takes the last time counter must still ask")
	}
}

// A second suspended card in exile doesn't react to the tick of the first.
func TestSuspendTickBesideAnotherSuspendedCardDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, me.ID, "Phyrexian Arena", "Enchantment", o8488PhyrexianArena, false)
	o8488SuspendedMox(g, me, 2)
	o8488SuspendedMox(g, opp, 1)
	effectstest.BeginUpkeep(t, g, me.ID)
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("a trigger-order prompt opened: %q", c.TriggerOrderWhy)
	}
}
