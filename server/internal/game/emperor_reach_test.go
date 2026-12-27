package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// emperor_reach_test.go: ADR 0250 §11's range-of-influence gates on
// effects, damage, triggers and choices (emperor_reach.go), one test per
// cited rule of the pinned CR (2026-09-25). Around the table the general
// on seat 0 reaches seats 5 and 1 and not 2, 3 or 4; the emperor on seat
// 1 reaches every seat but 4.

// resolvingAs runs fn as though a spell `ctrl` controls were resolving:
// the resolving slot and the resolution depth the engine sets while an
// item's effect runs (resolving_item.go, resolution_pause.go).
func resolvingAs(g *Game, ctrl uuid.UUID, fn func()) {
	g.WithWriteLock(func() {
		prevR, prevD := g.resolving, g.resolutionDepth
		g.resolving = &resolvingItem{item: &StackItem{ID: uuid.New(), Controller: ctrl}}
		g.resolutionDepth = 1
		defer func() { g.resolving, g.resolutionDepth = prevR, prevD }()
		fn()
	})
}

// CR 801.2 and 801.10: damage dealing is covered by the range of
// influence, so damage from a source to a player or permanent its
// controller can't reach is not dealt, and damage in range is.
func TestEmperorDamageOnlyWithinRange(t *testing.T) {
	g := newEmperorGame(t)
	me, far, near := g.Seats[0], g.Seats[3], g.Seats[5]
	var src, farBear, nearBear uuid.UUID
	g.WithWriteLock(func() {
		src = pushReadyAttackerForTest(g, me.ID, "Pinger", 1)
		farBear = pushReadyAttackerForTest(g, far.ID, "Far Bear", 2)
		nearBear = pushReadyAttackerForTest(g, near.ID, "Near Bear", 2)
	})
	farLife, nearLife := far.Life, near.Life
	g.WithWriteLock(func() {
		for _, id := range []uuid.UUID{far.ID, near.ID} {
			if err := g.DealDamageToPlayerForEffect(src, id, 3); err != nil {
				t.Fatalf("damage to player: %v", err)
			}
		}
		for _, id := range []uuid.UUID{farBear, nearBear} {
			if err := g.DealDamageToCreatureForEffect(src, id, 1); err != nil {
				t.Fatalf("damage to creature: %v", err)
			}
		}
	})
	if far.Life != farLife {
		t.Errorf("a player out of range took damage: life %d, was %d", far.Life, farLife)
	}
	if near.Life != nearLife-3 {
		t.Errorf("a player in range took %d, want 3", nearLife-near.Life)
	}
	if c, _ := battlefieldCardByID(g, farBear); c.DamageMarked != 0 {
		t.Errorf("a creature out of range has %d damage marked", c.DamageMarked)
	}
	if c, _ := battlefieldCardByID(g, nearBear); c.DamageMarked != 1 {
		t.Errorf("a creature in range has %d damage marked, want 1", c.DamageMarked)
	}
	// A free-for-all table deals the same damage across the table.
	ffa := newFourPlayerActiveGame(t)
	var s uuid.UUID
	ffa.WithWriteLock(func() { s = pushReadyAttackerForTest(ffa, ffa.Seats[0].ID, "Pinger", 1) })
	life := ffa.Seats[2].Life
	ffa.WithWriteLock(func() { _ = ffa.DealDamageToPlayerForEffect(s, ffa.Seats[2].ID, 3) })
	if ffa.Seats[2].Life != life-3 {
		t.Error("a free-for-all table stopped damage across the table")
	}
}

// CR 801.10: a spell or ability can't affect objects or players outside
// its controller's range; that part of the effect does nothing and the
// rest works normally. "Destroy all creatures", "each player draws",
// "each player loses 2 life" and "each player mills" as cast by the
// general on seat 0.
func TestEmperorEffectsSkipWhatIsOutOfRange(t *testing.T) {
	g := newEmperorGame(t)
	me, far, near := g.Seats[0], g.Seats[3], g.Seats[5]
	var farBear, nearBear, mine uuid.UUID
	g.WithWriteLock(func() {
		farBear = pushReadyAttackerForTest(g, far.ID, "Far Bear", 2)
		nearBear = pushReadyAttackerForTest(g, near.ID, "Near Bear", 2)
		mine = pushReadyAttackerForTest(g, me.ID, "My Bear", 2)
	})
	farHand, nearHand := len(far.Hand.Cards), len(near.Hand.Cards)
	farLib, nearLib := len(far.Library.Cards), len(near.Library.Cards)
	farLife, nearLife := far.Life, near.Life
	resolvingAs(g, me.ID, func() {
		for _, id := range []uuid.UUID{farBear, nearBear, mine} {
			_ = g.DestroyPermanentForEffect(id)
		}
		_ = g.DrawNForEffect(far.ID, 1)
		_ = g.DrawNForEffect(near.ID, 1)
		_ = g.LoseLifeEachKeyedForEffect(uuid.Nil, []uuid.UUID{far.ID, near.ID}, 2, KeyedTail{})
		_ = g.MillNForEffect(far.ID, 2)
	})
	if _, ok := battlefieldCardByID(g, farBear); !ok {
		t.Error("a creature out of range was destroyed")
	}
	for _, id := range []uuid.UUID{nearBear, mine} {
		if _, ok := battlefieldCardByID(g, id); ok {
			t.Errorf("a creature in range survived the destroy: %v", id)
		}
	}
	if len(far.Hand.Cards) != farHand || len(near.Hand.Cards) != nearHand+1 {
		t.Errorf("draws: far %d→%d, near %d→%d; want only the near player to draw", farHand, len(far.Hand.Cards), nearHand, len(near.Hand.Cards))
	}
	if far.Life != farLife || near.Life != nearLife-2 {
		t.Errorf("life: far %d→%d, near %d→%d; want only the near player to lose 2", farLife, far.Life, nearLife, near.Life)
	}
	if len(far.Library.Cards) != farLib || len(near.Library.Cards) != nearLib-1 {
		t.Errorf("libraries: far %d→%d, near %d→%d", farLib, len(far.Library.Cards), nearLib, len(near.Library.Cards))
	}
	// Outside a resolution (a player's own action, the sandbox) there is
	// no effect controller and nothing is gated.
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(farBear) })
	if _, ok := battlefieldCardByID(g, farBear); ok {
		t.Error("a destroy outside a resolution was gated")
	}
	// The same effect at a free-for-all table reaches across the table.
	ffa := newFourPlayerActiveGame(t)
	var b uuid.UUID
	ffa.WithWriteLock(func() { b = pushReadyAttackerForTest(ffa, ffa.Seats[2].ID, "Bear", 2) })
	resolvingAs(ffa, ffa.Seats[0].ID, func() { _ = ffa.DestroyPermanentForEffect(b) })
	if _, ok := battlefieldCardByID(ffa, b); ok {
		t.Error("a free-for-all table gated a destroy across the table")
	}
}

// CR 801.7: a triggered ability doesn't trigger unless its trigger event
// happens entirely within the range of influence of its source's
// controller. "Whenever a creature dies" on the general on seat 0 sees
// the near general's creature die and not the far general's; "whenever a
// player casts a spell" sees a cast in range only. The beginning of a
// step is the turn's, and is never gated.
func TestEmperorTriggersOnlyOnEventsInRange(t *testing.T) {
	g := newEmperorGame(t)
	me, far, near := g.Seats[0], g.Seats[3], g.Seats[5]
	var farBear, nearBear uuid.UUID
	g.WithWriteLock(func() {
		farBear = pushReadyAttackerForTest(g, far.ID, "Far Bear", 2)
		nearBear = pushReadyAttackerForTest(g, near.ID, "Near Bear", 2)
	})
	src := Card{InstanceID: uuid.New(), Owner: me.ID, Controller: me.ID}
	cases := []struct {
		name string
		ev   Event
		want bool
	}{
		{"far creature", Event{Kind: EventZoneMove, CardID: farBear}, false},
		{"near creature", Event{Kind: EventZoneMove, CardID: nearBear}, true},
		{"far cast", Event{Kind: EventCast, Actor: far.ID}, false},
		{"near cast", Event{Kind: EventCast, Actor: near.ID}, true},
		{"near source damages far player", Event{Kind: EventDealDamage, Actor: near.ID, Target: far.ID}, false},
		{"far upkeep", Event{Kind: EventStepBegan, Actor: far.ID}, true},
	}
	g.WithWriteLock(func() {
		for _, c := range cases {
			if got := g.triggerEventInInfluenceLocked(c.ev, src); got != c.want {
				t.Errorf("%s: triggers %v, want %v", c.name, got, c.want)
			}
		}
	})
	ffa := newFourPlayerActiveGame(t)
	ffa.WithWriteLock(func() {
		if !ffa.triggerEventInInfluenceLocked(Event{Kind: EventCast, Actor: ffa.Seats[2].ID}, Card{Controller: ffa.Seats[0].ID}) {
			t.Error("a free-for-all table gated a trigger across the table")
		}
	})
}

// CR 801.5a: a player asked to choose an object or player must choose
// one within their range of influence. The general on seat 0 asked to
// choose any player is offered seats 1 and 5 (and themselves), never 2,
// 3 or 4.
func TestEmperorChoosesOnlyWithinRange(t *testing.T) {
	g := newEmperorGame(t)
	me := g.Seats[0]
	var all []uuid.UUID
	for _, p := range g.Seats {
		all = append(all, p.ID)
	}
	resetProbes()
	g.WithWriteLock(func() {
		g.QueueChoosePlayerForEffect(ChoosePlayerPrompt{
			Chooser: me.ID, Among: all, Question: "test — choose a player", ThenKey: testProbeOptionThen,
		})
	})
	c := choosePlayerPromptFor(g, me.ID)
	if c == nil {
		t.Fatal("no prompt queued")
	}
	var seats []int
	for _, opt := range c.PickOptions {
		if p := g.playerByIDLocked(opt.Player); p != nil {
			seats = append(seats, p.Seat)
		}
	}
	slices.Sort(seats)
	if want := []int{0, 1, 5}; !slices.Equal(seats, want) {
		t.Errorf("offered seats %v, want %v", seats, want)
	}
	// Permanents too: "as this enters, choose a creature".
	var farBear, nearBear uuid.UUID
	g.WithWriteLock(func() {
		farBear = pushReadyAttackerForTest(g, g.Seats[3].ID, "Far Bear", 2)
		nearBear = pushReadyAttackerForTest(g, g.Seats[5].ID, "Near Bear", 2)
		g.QueueChoosePermanentAsEntersForEffect(me.ID, uuid.New(), "test — choose a creature", []uuid.UUID{farBear, nearBear})
	})
	var cards []uuid.UUID
	for _, pc := range g.PendingChoices {
		if pc != nil && pc.Kind == PendingChoiceChooseCards && pc.Chooser == me.ID {
			cards = pc.ChooseCards
		}
	}
	if !slices.Equal(cards, []uuid.UUID{nearBear}) {
		t.Errorf("offered %v, want only the near creature %v", cards, nearBear)
	}
}
