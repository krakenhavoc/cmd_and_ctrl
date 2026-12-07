package testsms

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const noydOracle = "a77dfaf3-0f89-4765-a3ab-e56e653ee296"

// noydClock replaces the table clocks' time source for the test, before
// the game is made, and returns the hand that moves it.
func noydClock(t *testing.T) *time.Time {
	t.Helper()
	now := time.Unix(1_800_000_000, 0)
	restore := game.SetWallClockNowForTest(func() time.Time { return now })
	t.Cleanup(restore)
	return &now
}

func noydCast(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
	t.Helper()
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, OracleID: noydOracle, Name: "Noyd, Keeper of the Void",
		TypeLine: "Legendary Creature — Alien Rabbit", ManaCost: "{B}", Colors: []string{"B"}, Power: 2, Toughness: 2,
		Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast Noyd: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g) // Noyd resolves
	effectstest.PassPriorityAroundTable(t, g) // its enters trigger resolves
	return id
}

func noydFoods(g *game.Game, controller uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == controller && c.IsToken() && c.HasSubtype("Food") {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

func noydMakeFood(t *testing.T, g *game.Game, p *game.Player) {
	t.Helper()
	g.WithWriteLock(func() {
		ctx := &effects.Context{Game: g}
		if err := (effects.CreateToken{Controller: p.ID, Template: effects.FoodToken(), N: 1}).Apply(ctx); err != nil {
			t.Fatalf("create Food: %v", err)
		}
	})
}

func TestS820NoydIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(noydOracle)
	if !ok || spec.Name != "Noyd, Keeper of the Void" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered %v: %+v", ok, spec)
	}
}

func TestS820NoydTimerRunsOutExilesNoydAndYourFoodsAndBansThem(t *testing.T) {
	now := noydClock(t)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	noyd := noydCast(t, g, me)
	if !g.Battlefield.Contains(noyd) {
		t.Fatal("Noyd did not enter")
	}
	var running bool
	g.ReadSnapshot(func() { running = g.WallTimerRunningLocked(me.ID) })
	if !running || len(g.WallTimers) != 1 {
		t.Fatalf("timers %+v, want one running for me", g.WallTimers)
	}
	noydMakeFood(t, g, me)
	noydMakeFood(t, g, opp)

	*now = now.Add(29 * time.Minute)
	if g.WallTimersDue() || g.FireEndedWallTimers() {
		t.Fatal("the timer ran out after 29 minutes")
	}
	// The table clock stands still while held.
	g.SetWallClockHeld(true)
	*now = now.Add(10 * time.Minute)
	if g.WallTimersDue() {
		t.Fatal("the timer ran while the table clock was held")
	}
	g.SetWallClockHeld(false)
	*now = now.Add(61 * time.Second)
	if !g.WallTimersDue() {
		t.Fatal("the timer has not run out after 30 minutes of table time")
	}
	if !g.FireEndedWallTimers() {
		t.Fatal("nothing fired")
	}
	if g.FireEndedWallTimers() {
		t.Error("the same timer was announced twice")
	}
	if len(g.StackMeta) == 0 {
		t.Fatal("the \"when it runs out\" trigger is not on the stack")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(noyd) || !g.Exile.Contains(noyd) {
		t.Error("Noyd did not deliver himself to exile")
	}
	if n := len(noydFoods(g, me.ID)); n != 0 {
		t.Errorf("%d of my Food tokens are still on the battlefield", n)
	}
	if n := len(noydFoods(g, opp.ID)); n != 1 {
		t.Errorf("the opponent has %d Food tokens, want theirs untouched", n)
	}
	// I can't create Food tokens for the rest of the game; others can.
	noydMakeFood(t, g, me)
	noydMakeFood(t, g, opp)
	if n := len(noydFoods(g, me.ID)); n != 0 {
		t.Errorf("I created %d Food tokens after the ban", n)
	}
	if n := len(noydFoods(g, opp.ID)); n != 2 {
		t.Errorf("the opponent has %d Food tokens, want 2: the ban is mine only", n)
	}
	// I can't cast Noyd for the rest of the game.
	again := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: again, OracleID: noydOracle, Name: "Noyd, Keeper of the Void",
		TypeLine: "Legendary Creature — Alien Rabbit", ManaCost: "{B}", Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, again, game.CastSpellParams{}); err == nil {
		t.Error("cast Noyd after the timer ran out")
	}
}

func TestS820NoydWithATimerRunningStartsNoSecondTimer(t *testing.T) {
	noydClock(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() {
		if _, err := g.StartWallTimerForEffect(me.ID, uuid.New(), time.Hour); err != nil {
			t.Fatalf("timer: %v", err)
		}
	})
	noydCast(t, g, me)
	if len(g.WallTimers) != 1 {
		t.Errorf("%d timers, want the one already running", len(g.WallTimers))
	}
}

func TestS820NoydLeftAndCameBackIsNotExiledButTheBansStand(t *testing.T) {
	now := noydClock(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	noyd := noydCast(t, g, me)
	// Noyd leaves; the timer and its trigger stay.
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(noyd); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	// A restore point carries the timer and its delayed trigger.
	g = effectstest.RestoreRoundTrip(t, g, true)
	me = g.Seats[g.Turn.ActiveSeat]
	*now = now.Add(31 * time.Minute)
	if !g.FireEndedWallTimers() {
		t.Fatal("the restored timer did not run out")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(noyd) {
		t.Error("the Noyd card in the graveyard was moved: it is a new object")
	}
	noydMakeFood(t, g, me)
	if n := len(noydFoods(g, me.ID)); n != 0 {
		t.Errorf("I created %d Food tokens after the ban", n)
	}
}

func TestS820NoydVoidMakesAFoodAtYourEndStep(t *testing.T) {
	noydClock(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), OracleID: noydOracle, Name: "Noyd, Keeper of the Void",
		TypeLine: "Legendary Creature — Alien Rabbit", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	victim := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(victim); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(noydFoods(g, me.ID)); n != 1 {
		t.Errorf("%d Food tokens at my end step after a nonland permanent left, want 1", n)
	}
}
