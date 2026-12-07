package game

import (
	"testing"

	"github.com/google/uuid"
)

// draw_from_anywhere.go (S82, Heart of a Duelist): the controller of a
// DrawsFromAnywhere permanent names, for each card they draw, its position
// counted from the top.

func withDrawsFromAnywhere(t *testing.T) {
	t.Helper()
	prev := CatalogDrawsFromAnywhere
	CatalogDrawsFromAnywhere = func(key string) bool { return key == "test-heart" }
	t.Cleanup(func() { CatalogDrawsFromAnywhere = prev })
}

func drawPositionPrompt(g *Game, who uuid.UUID) *PendingChoice {
	var out *PendingChoice
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == PendingChoicePayAmount && c.Chooser == who && c.PickThen == drawPositionChosen.Key() {
				out = c
			}
		}
	})
	return out
}

var drawPositionThenRan int

var drawPositionThen = RegisterDrawThen("test/draw-position-then", func(_ *Game, _ DrawThen) error {
	drawPositionThenRan++
	return nil
})

// A "draw two, then …" asks once per card, takes the named card each time,
// and runs its "then" only after the second answer.
func TestDrawFromAnywhereAsksForEachCard(t *testing.T) {
	withDrawsFromAnywhere(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me := g.Seats[0]
	lib := searchLibraryOf(me, "e", "d", "c", "b", "a") // bottom first: "a" is the top
	pushBattlefieldForTest(g, me.ID, "Heart", "Enchantment", "test-heart")
	drawPositionThenRan = 0
	hand0 := handSize(me)
	g.WithWriteLock(func() {
		if err := g.DrawNThenForEffect(me.ID, 2, DrawThen{Ref: drawPositionThen, Player: me.ID}); err != nil {
			t.Fatal(err)
		}
	})
	p := drawPositionPrompt(g, me.ID)
	if p == nil || p.PayAmount == nil {
		t.Fatal("the first draw asked nothing")
	}
	if p.PayAmount.Min != 1 || p.PayAmount.Max != 5 || p.PayAmount.Goal != 1 || p.PayAmount.Resource != PayResourceNone {
		t.Errorf("prompt bounds %+v, want 1..5 opening on 1, nothing paid", *p.PayAmount)
	}
	if handSize(me) != hand0 || drawPositionThenRan != 0 {
		t.Fatal("a card was drawn, or the then ran, before the answer")
	}
	if err := g.ResolvePayAmount(p.ID, me.ID, 3); err != nil {
		t.Fatal(err)
	}
	if !me.Hand.Contains(lib[2]) || handSize(me) != hand0+1 {
		t.Fatalf("the first answer did not draw the third card from the top")
	}
	if drawPositionThenRan != 0 {
		t.Fatal("the then ran before the second card")
	}
	p = drawPositionPrompt(g, me.ID)
	if p == nil || p.PayAmount.Max != 4 {
		t.Fatalf("the second draw asked %v, want a 1..4 question", p)
	}
	if err := g.ResolvePayAmount(p.ID, me.ID, 4); err != nil {
		t.Fatal(err)
	}
	if !me.Hand.Contains(lib[0]) || handSize(me) != hand0+2 {
		t.Error("the second answer did not draw the bottom card")
	}
	if drawPositionThenRan != 1 {
		t.Errorf("the then ran %d times, want once", drawPositionThenRan)
	}
	if len(g.parkedDraws) != 0 {
		t.Errorf("%d parked draws left over", len(g.parkedDraws))
	}
	var drawEvents int
	for _, e := range g.Events {
		if e.Kind == EventDrawCard && e.Actor == me.ID {
			drawEvents++
		}
	}
	if drawEvents != 2 {
		t.Errorf("%d draw events, want 2: the cards are still drawn", drawEvents)
	}
}

// Nobody is asked when there is no choice, for another player's draw, or
// once the permanent is gone; and under River Song the bottom card is drawn.
func TestDrawFromAnywhereAsksOnlyWhenThereIsAChoice(t *testing.T) {
	withDrawsFromAnywhere(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me, opp := g.Seats[0], g.Seats[1]
	heart := pushBattlefieldForTest(g, me.ID, "Heart", "Enchantment", "test-heart")
	searchLibraryOf(opp, "y", "x")
	only := searchLibraryOf(me, "only")
	g.WithWriteLock(func() {
		_ = g.DrawNForEffect(me.ID, 1)
		_ = g.DrawNForEffect(opp.ID, 1)
	})
	if drawPositionPrompt(g, me.ID) != nil || drawPositionPrompt(g, opp.ID) != nil {
		t.Fatal("a one-card library or an opponent's draw asked")
	}
	if !me.Hand.Contains(only[0]) {
		t.Error("the only card was not drawn")
	}

	prev := CatalogDrawsFromBottom
	CatalogDrawsFromBottom = func(key string) bool { return key == "test-river" }
	t.Cleanup(func() { CatalogDrawsFromBottom = prev })
	lib := searchLibraryOf(me, "bottom", "top")
	river := pushBattlefieldForTest(g, me.ID, "River", "Legendary Creature — Human", "test-river")
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) })
	if drawPositionPrompt(g, me.ID) != nil || !me.Hand.Contains(lib[0]) {
		t.Error("under River Song the draw asked, or did not take the bottom card")
	}

	lib = searchLibraryOf(me, "bottom", "top")
	g.WithWriteLock(func() {
		_, _ = g.Battlefield.Remove(river)
		_, _ = g.Battlefield.Remove(heart)
		_ = g.DrawNForEffect(me.ID, 1)
	})
	if drawPositionPrompt(g, me.ID) != nil || !me.Hand.Contains(lib[1]) {
		t.Error("with the permanent gone the draw asked, or did not take the top card")
	}
}

// The draw step's draw asks too, and the question is a restore point: a
// restored game answers it and draws the named card.
func TestDrawFromAnywhereInTheDrawStepSurvivesASnapshot(t *testing.T) {
	withDrawsFromAnywhere(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	next := g.Seats[1]
	lib := searchLibraryOf(next, "c", "b", "a")
	pushBattlefieldForTest(g, next.ID, "Heart", "Enchantment", "test-heart")
	hand0 := handSize(next)
	for g.Turn.Step != StepDraw || g.activeSeatIDLocked() != next.ID {
		before := g.Turn
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
		if g.Turn == before {
			t.Fatalf("stuck at %v", before)
		}
	}
	p := drawPositionPrompt(g, next.ID)
	if p == nil {
		t.Fatal("the draw step's draw asked nothing")
	}
	if handSize(next) != hand0 {
		t.Fatal("the draw step drew before the answer")
	}
	_, restored := roundTrip(t, g)
	rp := restored.Seats[1]
	rq := drawPositionPrompt(restored, rp.ID)
	if rq == nil {
		t.Fatal("the restored game lost the question")
	}
	if err := restored.ResolvePayAmount(rq.ID, rp.ID, 2); err != nil {
		t.Fatal(err)
	}
	if !rp.Hand.Contains(lib[1]) || rp.Hand.Size() != hand0+1 {
		t.Error("the restored answer did not draw the second card from the top")
	}
}
