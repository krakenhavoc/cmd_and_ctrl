package game

import (
	"testing"

	"github.com/google/uuid"
)

// entry_exile_from_graveyard_test.go — ADR 0170 amendment 2026-12-01: an
// entry card choice that EXILES cards from the chooser's own graveyard
// (CR 701.13a), with a fixed count and an "if you can't" branch, followed
// by one counter question per card exiled (Frankenstein's Monster: "As
// this creature enters, exile X creature cards from your graveyard. If
// you can't, put this creature into its owner's graveyard instead ...
// For each creature card exiled this way, this creature enters with a
// +2/+0, +1/+1, or +0/+2 counter on it.").
//
// CR 614.1c, 614.12: the choices are made before the permanent enters,
// so its counters are on it as it arrives. CR 122.1a: each counter adds
// its numbers to power and toughness.

// efgShape registers the Monster's replacement on one card, without the
// catalog. n > 0 is a fixed count; n == 0 reads X off the entry
// (CountIsX).
func efgShape(g *Game, cardID, chooser uuid.UUID, n int) {
	g.RegisterReplacementForTest(ReplacementEffect{
		Watches:         []EventKind{EventZoneMove},
		SelfReplacement: true,
		EntryOnly:       true,
		EntryCardChoice: &EntryCardChoice{
			Action:         EntryCardExileFromGraveyard,
			Matches:        func(c Card) bool { return c.IsCreature() },
			Min:            n,
			Max:            n,
			CountIsX:       n == 0,
			CounterPerCard: []string{"+2/+0", CounterPlusOne, "+0/+2"},
		},
		AppliesTo: func(ev *ReplacementEvent, _ *Game, _ *Card) bool {
			return ev.Kind == RepEventMove && ev.CardID == cardID && ev.NewZone == ZoneBattlefield
		},
		Replace: func(ev *ReplacementEvent, _ *Game, _ *Card) error {
			ev.NewZone = ZoneGraveyard
			ev.NewZoneOwner = chooser
			return nil
		},
		Controller: func(*ReplacementEvent, *Game, *Card) uuid.UUID { return chooser },
		Label:      "test: exile creature cards from your graveyard",
	})
}

func efgGrave(p *Player, name, typeLine string) uuid.UUID {
	c := Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, Owner: p.ID, Controller: p.ID}
	p.Graveyard.PushTop(c)
	return c.InstanceID
}

func efgPrompt(g *Game, kind PendingChoiceKind) *PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == kind {
			return c
		}
	}
	return nil
}

// efgPut puts the creature from its owner's library onto the battlefield
// through a resumable entry (not a resolving spell, so X is 0).
func efgPut(t *testing.T, g *Game, me *Player, n int) uuid.UUID {
	t.Helper()
	c := Card{InstanceID: uuid.New(), Name: "Monster", TypeLine: "Creature — Zombie", Owner: me.ID, Controller: me.ID, Power: 0, Toughness: 1}
	me.Library.PushTop(c)
	g.mu.Lock()
	efgShape(g, c.InstanceID, me.ID, n)
	err := g.PutCardsFromLibraryOntoBattlefieldKeyedForEffect([]uuid.UUID{c.InstanceID}, LibraryEntryOptions{Controller: me.ID},
		hookTail(func(*Game, TailOutcome) error { return nil }))
	g.mu.Unlock()
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	return c.InstanceID
}

func efgCounterIndex(t *testing.T, p *PendingChoice, kind string) int {
	t.Helper()
	for i, o := range p.PickOptions {
		if o.Label == kind {
			return i
		}
	}
	t.Fatalf("options %+v do not offer %s", p.PickOptions, kind)
	return -1
}

// The positive case: two creature cards from the chooser's own graveyard,
// then one counter question per card, and the creature enters with both
// counters already on it (CR 614.12, 122.1a).
func TestEntryExileFromGraveyardExilesThenAsksACounterPerCard(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := efgGrave(me, "A", "Creature — Bear")
	b := efgGrave(me, "B", "Creature — Bear")
	spell := efgGrave(me, "S", "Sorcery")
	theirs := efgGrave(opp, "T", "Creature — Bear")

	id := efgPut(t, g, me, 2)
	p := efgPrompt(g, PendingChoiceEntryExileFromGraveyard)
	if p == nil {
		t.Fatal("no entry_exile_from_graveyard prompt")
	}
	if p.ChooseMin != 2 || p.ChooseMax != 2 {
		t.Errorf("bounds %d..%d, want 2..2", p.ChooseMin, p.ChooseMax)
	}
	for _, c := range p.ChooseCards {
		if c == spell || c == theirs {
			t.Errorf("offered %v: a noncreature card or another player's graveyard", c)
		}
	}
	if err := g.ResolveEntryCardChoice(p.ID, me.ID, []uuid.UUID{a, b}); err != nil {
		t.Fatalf("resolve exile: %v", err)
	}
	if !g.Exile.Contains(a) || !g.Exile.Contains(b) {
		t.Fatal("the named cards were not exiled (CR 701.13a)")
	}
	if g.Battlefield.Contains(id) {
		t.Fatal("entered before the counter questions")
	}
	for i, kind := range []string{"+2/+0", CounterPlusOne} {
		q := efgPrompt(g, PendingChoiceEntryCounterKind)
		if q == nil {
			t.Fatalf("no counter question %d", i+1)
		}
		if q.Count != 2-i {
			t.Errorf("question %d counts %d left, want %d", i+1, q.Count, 2-i)
		}
		if err := g.ResolveEntryCounterKind(q.ID, me.ID, efgCounterIndex(t, q, kind)); err != nil {
			t.Fatalf("resolve counter %s: %v", kind, err)
		}
	}
	c := findBattlefieldCard(g, id)
	if c == nil {
		t.Fatal("did not enter after the last counter")
	}
	if c.Counters["+2/+0"] != 1 || c.Counters[CounterPlusOne] != 1 {
		t.Errorf("counters %v, want one +2/+0 and one +1/+1", c.Counters)
	}
	if c.PowerForComparison() != 3 || c.CurrentToughness() != 2 {
		t.Errorf("P/T %d/%d, want 3/2", c.PowerForComparison(), c.CurrentToughness())
	}
}

// "If you can't": fewer candidates than the count applies Replace without
// asking, and nothing is exiled.
func TestEntryExileFromGraveyardShortfallAppliesReplace(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	a := efgGrave(me, "A", "Creature — Bear")
	id := efgPut(t, g, me, 2)
	if p := efgPrompt(g, PendingChoiceEntryExileFromGraveyard); p != nil {
		t.Fatalf("asked with one candidate for two: %+v", p)
	}
	if g.Battlefield.Contains(id) || !me.Graveyard.Contains(id) {
		t.Error("the creature did not go to its owner's graveyard instead")
	}
	if !me.Graveyard.Contains(a) {
		t.Error("the lone candidate was exiled")
	}
}

// CR 107.3m, 107.3g: a count of X on an entry that was not a resolving
// spell is 0. Nothing is asked, neither branch applies, and it enters
// with no counters.
func TestEntryExileFromGraveyardCountIsXIsZeroOffTheStack(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	a := efgGrave(me, "A", "Creature — Bear")
	id := efgPut(t, g, me, 0)
	if len(g.PendingChoices) != 0 {
		t.Fatalf("asked with X = 0: %+v", g.PendingChoices)
	}
	c := findBattlefieldCard(g, id)
	if c == nil {
		t.Fatal("did not enter with X = 0")
	}
	if len(c.Counters) != 0 || !me.Graveyard.Contains(a) {
		t.Errorf("counters %v, graveyard card exiled %v: want nothing done", c.Counters, !me.Graveyard.Contains(a))
	}
}

// The refusals: the wrong number of cards, a card the clause does not
// admit, the wrong chooser, and an out-of-range counter.
func TestEntryExileFromGraveyardRefusals(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := efgGrave(me, "A", "Creature — Bear")
	b := efgGrave(me, "B", "Creature — Bear")
	spell := efgGrave(me, "S", "Sorcery")
	efgPut(t, g, me, 2)
	p := efgPrompt(g, PendingChoiceEntryExileFromGraveyard)
	if p == nil {
		t.Fatal("no prompt")
	}
	for _, bad := range [][]uuid.UUID{nil, {a}, {a, spell}} {
		if err := g.ResolveEntryCardChoice(p.ID, me.ID, bad); err == nil {
			t.Fatalf("answer %v accepted", bad)
		}
	}
	if err := g.ResolveEntryCardChoice(p.ID, opp.ID, []uuid.UUID{a, b}); err == nil {
		t.Fatal("another player answered")
	}
	if err := g.ResolveEntryCardChoice(p.ID, me.ID, []uuid.UUID{a, b}); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	q := efgPrompt(g, PendingChoiceEntryCounterKind)
	if q == nil {
		t.Fatal("no counter question")
	}
	for _, idx := range []int{-1, len(q.PickOptions)} {
		if err := g.ResolveEntryCounterKind(q.ID, me.ID, idx); err == nil {
			t.Fatalf("counter index %d accepted", idx)
		}
	}
	if err := g.ResolveEntryCounterKind(q.ID, opp.ID, 0); err == nil {
		t.Fatal("another player answered the counter question")
	}
}
