package game

import (
	"testing"

	"github.com/google/uuid"
)

// draw_modified_test.go — S82 (#5458): a draw replacement whose body draws
// (DrawDone.DrawModified, CR 614.5) with a rider on the card it draws, and
// Mangara's Tome's one-shot replacement from a linked pile.

var (
	riderSaw    []uuid.UUID
	riderParked uuid.UUID

	testRiderRecords = RegisterDrawAfter("test/draw-modified-records", func(g *Game, _, _, card uuid.UUID, done DrawDone) error {
		riderSaw = append(riderSaw, card)
		return done.Run(g)
	})
	testRiderParks = RegisterDrawAfter("test/draw-modified-parks", func(g *Game, _, _, card uuid.UUID, done DrawDone) error {
		riderSaw = append(riderSaw, card)
		riderParked = done.Park(g)
		return nil
	})
	testDrawModifiedRecords = RegisterDrawInstead("test/draw-modified-records", func(g *Game, _, source uuid.UUID, done DrawDone) error {
		return done.DrawModified(g, testRiderRecords, source)
	})
	testDrawModifiedParks = RegisterDrawInstead("test/draw-modified-parks", func(g *Game, _, source uuid.UUID, done DrawDone) error {
		return done.DrawModified(g, testRiderParks, source)
	})
)

// drawModifiedReplacement is "if <owner> would draw a card, instead they
// draw a card and <rider>".
func drawModifiedReplacement(owner uuid.UUID, body DrawInsteadRef, label string) ReplacementEffect {
	return ReplacementEffect{
		Watches: []EventKind{EventDrawCard},
		AppliesTo: func(ev *ReplacementEvent, _ *Game, _ *Card) bool {
			return ev.Kind == RepEventDraw && ev.DrawCount > 0 && ev.DrawPlayer == owner
		},
		DrawInstead: body,
		Controller:  func(*ReplacementEvent, *Game, *Card) uuid.UUID { return owner },
		Label:       label,
	}
}

// CR 614.5: the modified draw is not replaced by the effect that made it,
// so one draw draws one card, once, and the rider sees that card.
func TestADrawModifiedByItsOwnReplacementDrawsOnceWithTheRider(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	ids := stockLibrary(p, 5)
	riderSaw = nil
	before, from := handSize(p), len(g.Events)
	g.WithWriteLock(func() {
		g.RegisterReplacementForTest(drawModifiedReplacement(p.ID, testDrawModifiedRecords, "modified"))
		if err := g.DrawNForEffect(p.ID, 1); err != nil {
			t.Fatalf("DrawNForEffect: %v", err)
		}
	})
	if got := handSize(p) - before; got != 1 {
		t.Fatalf("drew %d cards, want 1", got)
	}
	if n := countDrawEventsSince(g, from, p.ID); n != 1 {
		t.Errorf("%d draw events, want 1 (the modified draw is a real draw)", n)
	}
	if len(riderSaw) != 1 || riderSaw[0] != ids[0] {
		t.Fatalf("rider saw %v, want the top card %s", riderSaw, ids[0])
	}
}

// CR 614.5 bars only the effect that made the modified draw: a doubler
// still applies to it.
func TestAnotherReplacementStillAppliesToAModifiedDraw(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	stockLibrary(p, 6)
	riderSaw = nil
	before := handSize(p)
	g.WithWriteLock(func() {
		g.RegisterReplacementForTest(drawModifiedReplacement(p.ID, testDrawModifiedRecords, "modified"))
		g.RegisterReplacementForTest(drawCountReplacement(p.ID, timesTwoForTest, "double"))
	})
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(p.ID, 1); err != nil {
			t.Fatalf("DrawNForEffect: %v", err)
		}
	})
	// Two effects apply to one draw: its player orders them (CR 616.1).
	for i := 0; i < 4; i++ {
		var c *PendingChoice
		for _, pc := range g.PendingChoices {
			if pc != nil && pc.Kind == PendingChoiceReplacementOrder {
				c = pc
			}
		}
		if c == nil {
			break
		}
		if err := g.ResolveReplacementOrder(c.ID, c.Chooser, c.ReplacementEffectIDs); err != nil {
			t.Fatalf("order: %v", err)
		}
	}
	if got := handSize(p) - before; got != 2 {
		t.Fatalf("drew %d cards, want 2 (the doubler applied as well)", got)
	}
	if len(riderSaw) == 0 {
		t.Error("the rider never ran")
	}
}

// A rider that stops to ask holds the rest of the instruction, and the
// frame it holds is plain data: a restored game finishes the "draw two".
func TestARiderHoldsTheRestOfTheDrawAcrossASnapshot(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	ids := stockLibrary(p, 5)
	riderSaw, riderParked = nil, uuid.Nil
	before := handSize(p)
	g.WithWriteLock(func() {
		g.RegisterReplacementForTest(drawModifiedReplacement(p.ID, testDrawModifiedParks, "modified"))
		if err := g.DrawNForEffect(p.ID, 2); err != nil {
			t.Fatalf("DrawNForEffect: %v", err)
		}
	})
	if got := handSize(p) - before; got != 1 || riderParked == uuid.Nil {
		t.Fatalf("after the first card: drew %d, parked %v; want 1 and a parked frame", got, riderParked)
	}
	_, restored := roundTrip(t, g)
	rp := restored.Seats[0]
	rbefore := handSize(rp)
	restored.WithWriteLock(func() {
		restored.testReplacements = nil
		if err := DrawDoneByID(riderParked).Run(restored); err != nil {
			t.Fatalf("resume: %v", err)
		}
	})
	if got := handSize(rp) - rbefore; got != 1 {
		t.Fatalf("the restored game drew %d more, want the second card", got)
	}
	if !rp.Hand.Contains(ids[1]) {
		t.Error("the second card drawn is not the next one down")
	}
}

// Mangara's Tome's record: the next draw puts the top of the pile linked to
// the named object into its owner's hand, not a draw; the draw after is
// ordinary. A pile linked to an earlier object of the same card is not it
// (CR 400.7).
func TestTheNextDrawComesFromTheLinkedPileOnce(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	lib := stockLibrary(p, 5)
	source := uuid.New()
	pile := PermissionCardRef{ID: source, Epoch: 2}
	stale := uuid.New()
	under, top := uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		for _, c := range []Card{
			{InstanceID: under, Name: "Pile Under", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID, ExiledWith: pile, FaceDown: true, FaceDownKind: FaceDownExiled},
			{InstanceID: stale, Name: "Old Pile", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID, ExiledWith: PermissionCardRef{ID: source, Epoch: 1}},
			{InstanceID: top, Name: "Pile Top", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID, ExiledWith: pile, FaceDown: true, FaceDownKind: FaceDownExiled},
		} {
			g.Exile.PushTop(c)
		}
		if !g.NextDrawFromLinkedPileForEffect(source, p.ID, ObjectRef(pile), "test tome") {
			t.Fatal("no record written")
		}
	})
	from := len(g.Events)
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(p.ID, 2); err != nil {
			t.Fatalf("DrawNForEffect: %v", err)
		}
	})
	if !p.Hand.Contains(top) || p.Hand.Contains(under) || p.Hand.Contains(stale) {
		t.Fatalf("pile top in hand %v, under %v, stale %v", p.Hand.Contains(top), p.Hand.Contains(under), p.Hand.Contains(stale))
	}
	if !p.Hand.Contains(lib[0]) || p.Hand.Contains(lib[1]) {
		t.Fatal("the second draw of the two is an ordinary draw of the top card")
	}
	if n := countDrawEventsSince(g, from, p.ID); n != 1 {
		t.Errorf("%d draw events, want 1 (the pile card was not drawn)", n)
	}
	for _, c := range p.Hand.Cards {
		if c.InstanceID == top && c.FaceDown {
			t.Error("the card is face down in hand")
		}
	}
}

// Shuffling a linked pile reorders only the pile's cards within exile.
func TestShufflingALinkedPileLeavesOtherExiledCardsInPlace(t *testing.T) {
	g := newActiveGame(t)
	p := g.Seats[0]
	pile := PermissionCardRef{ID: uuid.New(), Epoch: 1}
	var linked []uuid.UUID
	others := map[int]uuid.UUID{}
	g.WithWriteLock(func() {
		for i := 0; i < 12; i++ {
			c := Card{InstanceID: uuid.New(), Name: "Exiled", Owner: p.ID, Controller: p.ID}
			if i%3 == 0 {
				others[i] = c.InstanceID
			} else {
				c.ExiledWith = pile
				linked = append(linked, c.InstanceID)
			}
			g.Exile.PushTop(c)
		}
		g.ShuffleExiledWithForEffect(pile, p.ID)
	})
	for i, id := range others {
		if g.Exile.Cards[i].InstanceID != id {
			t.Fatalf("an unlinked card moved from slot %d", i)
		}
	}
	seen := map[uuid.UUID]bool{}
	for _, c := range g.Exile.Cards {
		if c.ExiledWith == pile {
			seen[c.InstanceID] = true
		}
	}
	if len(seen) != len(linked) {
		t.Fatalf("the pile lost cards: %d of %d", len(seen), len(linked))
	}
}
