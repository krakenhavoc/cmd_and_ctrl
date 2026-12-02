package game

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

// exile_countdown_test.go — #5458's granted countdown (Uvilda, Dean of
// Perfection): an exiled card given "at the beginning of your upkeep, if
// this card is exiled, remove a refine counter from it" and "when the last
// refine counter is removed from this card, if it's exiled, you may cast it.
// It costs {4} less to cast this way" (CR 113.10, 603.4, 608.2g, 601.2f).

const countdownTestCounter = "refine"

// exileForCountdown puts a sorcery of `cost` in exile as p's own, with n
// refine counters and the countdown, and returns its id.
func exileForCountdown(t *testing.T, g *Game, p *Player, cost string, n int) uuid.UUID {
	t.Helper()
	c := NewCard("Test Sorcery", p.ID)
	c.TypeLine = "Sorcery"
	c.ManaCost = cost
	var ok bool
	var err error
	g.WithWriteLock(func() {
		g.Exile.PushTop(c)
		err = g.AddCounterForEffect(c.InstanceID, countdownTestCounter, n)
		ok = g.GrantExileCountdownForEffect(c.InstanceID, countdownTestCounter, 4)
	})
	if err != nil || !ok {
		t.Fatalf("grant: ok=%v err=%v", ok, err)
	}
	return c.InstanceID
}

func refineCounters(g *Game, id uuid.UUID) int {
	var n int
	g.WithWriteLock(func() {
		if c := exiledCardByIDLocked(g, id); c != nil {
			n = c.Counters[countdownTestCounter]
		}
	})
	return n
}

// TestAnExileCountdownTicksOnTheOwnersUpkeepAndOffersACheaperCast — the
// owner's upkeep removes a counter (CR 603.4: the card is exiled), and the
// last removal offers the cast during that resolution (CR 608.2g) at the
// card's cost less {4} (CR 601.2f): a {4}{U} sorcery for {U}.
func TestAnExileCountdownTicksOnTheOwnersUpkeepAndOffersACheaperCast(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	withCatalogTriggers(t, func(string) []TriggeredAbility { return nil })
	id := exileForCountdown(t, g, me, "{4}{U}", 2)

	upkeepFor(t, g, 1)
	settleStack(t, g)
	if n := refineCounters(g, id); n != 2 {
		t.Fatalf("an opponent's upkeep removed a counter: %d left, want 2", n)
	}
	upkeepFor(t, g, 0)
	settleStack(t, g)
	if n := refineCounters(g, id); n != 1 {
		t.Fatalf("after one upkeep: %d refine counters, want 1", n)
	}
	if pendingChoiceOfKind(g, PendingChoiceResolutionCast) != nil {
		t.Fatal("the cast was offered before the last counter came off")
	}
	upkeepFor(t, g, 0)
	settleStack(t, g)
	if n := refineCounters(g, id); n != 0 {
		t.Fatalf("after two upkeeps: %d refine counters, want 0", n)
	}
	if pendingChoiceOfKind(g, PendingChoiceResolutionCast) == nil {
		t.Fatal("the last removal offered no cast")
	}
	perm := grantOn(g, me.ID, id, ZoneExile)
	if perm == nil || perm.CostLess != 4 || perm.Cost != "" || perm.GrantsHaste {
		t.Fatalf("the offer granted %+v, want a paid cast costing {4} less, no haste", perm)
	}
	// Nothing in the pool: not even {U} is paid.
	if err := g.CastSpell(me.ID, id, CastSpellParams{Strict: true, FromZone: "exile"}); err == nil {
		t.Fatal("cast with an empty pool")
	}
	g.WithWriteLock(func() { me.ManaPool.AddMana(ManaToken{Color: "U"}) })
	if err := g.CastSpell(me.ID, id, CastSpellParams{Strict: true, FromZone: "exile"}); err != nil {
		t.Fatalf("the {4}-less cast for {U}: %v", err)
	}
}

// TestAnExileCountdownLastCounterRemovedAnotherWayStillOffersTheCast — the
// second ability watches the last counter's removal, not the upkeep.
func TestAnExileCountdownLastCounterRemovedAnotherWayStillOffersTheCast(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	withCatalogTriggers(t, func(string) []TriggeredAbility { return nil })
	id := exileForCountdown(t, g, me, "{1}{U}", 3)
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(id, countdownTestCounter, -3); err != nil {
			t.Fatalf("remove: %v", err)
		}
	})
	settleStack(t, g)
	if grantOn(g, me.ID, id, ZoneExile) == nil {
		t.Fatal("removing every refine counter at once offered no cast")
	}
}

// TestAnExileCountdownIsTheExiledObjectsOnly — CR 400.7: a card that leaves
// exile, even straight back, is a new object without the countdown, and an
// empty counter or a card not in exile grants nothing.
func TestAnExileCountdownIsTheExiledObjectsOnly(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	withCatalogTriggers(t, func(string) []TriggeredAbility { return nil })
	id := exileForCountdown(t, g, me, "{1}{U}", 2)
	g.WithWriteLock(func() {
		if g.GrantExileCountdownForEffect(id, "", 4) {
			t.Error("an empty counter granted a countdown")
		}
		if g.GrantExileCountdownForEffect(uuid.New(), countdownTestCounter, 4) {
			t.Error("a card not in exile was granted a countdown")
		}
	})
	if _, err := MoveCard(g.Exile, me.Hand, id); err != nil {
		t.Fatalf("MoveCard: %v", err)
	}
	if c := handCard(me, id); c == nil || c.ExileCountdown.Active() {
		t.Fatalf("the card in hand kept the countdown: %+v", c)
	}
	if _, err := MoveCard(me.Hand, g.Exile, id); err != nil {
		t.Fatalf("MoveCard back: %v", err)
	}
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(id, countdownTestCounter, 1); err != nil {
			t.Fatalf("counter: %v", err)
		}
	})
	upkeepFor(t, g, 0)
	settleStack(t, g)
	if n := refineCounters(g, id); n != 1 {
		t.Errorf("a card exiled again ticked down: %d refine counters, want 1", n)
	}
	if grantOn(g, me.ID, id, ZoneExile) != nil {
		t.Error("a card that left exile and came back was offered a cast")
	}
}

// TestAnExileCountdownSurvivesASnapshotRoundTrip — the countdown is plain
// data on the card (exileCountdown), additive within the version.
func TestAnExileCountdownSurvivesASnapshotRoundTrip(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	withCatalogTriggers(t, func(string) []TriggeredAbility { return nil })
	id := exileForCountdown(t, g, me, "{4}{U}", 1)
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var back GameSnapshot
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	restored, err := back.RestoreStrict()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	var cd ExileCountdown
	restored.WithWriteLock(func() {
		if c := exiledCardByIDLocked(restored, id); c != nil {
			cd = c.ExileCountdown
		}
	})
	if cd != (ExileCountdown{Counter: countdownTestCounter, CostLess: 4}) {
		t.Fatalf("restored countdown %+v", cd)
	}
	upkeepFor(t, restored, 0)
	settleStack(t, restored)
	if grantOn(restored, me.ID, id, ZoneExile) == nil {
		t.Error("the restored countdown offered no cast on its last tick")
	}
}

// Alaundo the Seer's variant (#5490): the grant is the last-counter ability
// alone (no upkeep trigger), the cast is free, and it survives a snapshot
// round trip with its three bits.
func TestAnExileCountdownWithoutUpkeepDerivesOnlyTheCastTrigger(t *testing.T) {
	full := ExileCountdown{Counter: "time", NoUpkeep: true, Free: true, HasteUntilEndOfTurn: true}
	rows := exileCountdownTriggers(full)
	if len(rows) != 1 || len(rows[0].Watches) != 1 || rows[0].Watches[0] != EventCounterPlaced {
		t.Fatalf("a no-upkeep countdown derives %d triggers, want only the last-counter one", len(rows))
	}
	if rows := exileCountdownTriggers(ExileCountdown{Counter: "refine", CostLess: 4}); len(rows) != 2 {
		t.Errorf("an ordinary countdown derives %d triggers, want 2", len(rows))
	}
	want := "When the last time counter is removed from this card, if it's exiled, you may cast it without paying its mana cost. If you cast a creature spell this way, it gains haste until end of turn."
	if got := ExileCountdownCastLabel(full); got != want {
		t.Errorf("label %q, want %q", got, want)
	}
	back := exileCountdownFromSnapshot(exileCountdownToSnapshot(full))
	if back != full {
		t.Errorf("snapshot round trip: %+v, want %+v", back, full)
	}
}
