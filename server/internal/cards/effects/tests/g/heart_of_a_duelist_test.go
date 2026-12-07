package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const heartOfADuelistOracle = "b7608bd3-8e59-494b-a737-ee25a9b39db7"

// heartDrawPrompt is the open draw-position question owed by `who`, or nil.
func heartDrawPrompt(g *game.Game, who uuid.UUID) *game.PendingChoice {
	c := effectstest.PayAmountPrompt(g, who)
	if c == nil || c.PayAmount == nil || c.PayAmount.Resource != game.PayResourceNone || c.PayAmount.Min != 1 {
		return nil
	}
	return c
}

// Heart of a Duelist, cast and resolved: its enters trigger's draw asks
// which card to take, and so does every later draw its controller makes; an
// opponent's draw does not ask, and once the Heart is gone neither does its
// controller's.
func TestHeartOfADuelistDrawsFromAnywhereInTheLibrary(t *testing.T) {
	spec, ok := effects.Lookup(heartOfADuelistOracle)
	if !ok || spec.Name != "Heart of a Duelist" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 || !spec.DrawsFromAnywhere {
		t.Fatalf("catalog entry %+v", spec)
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	lib := effectstest.SeedLibrary(me, "First", "Second", "Third")
	hand0 := me.Hand.Size()

	effectstest.FillPoolColored(me, "U", 2)
	heart := game.Card{InstanceID: uuid.New(), Name: "Heart of a Duelist", TypeLine: "Enchantment",
		ManaCost: "{1}{U}", OracleID: heartOfADuelistOracle, Owner: me.ID, Controller: me.ID}
	effectstest.CastFromHandAndResolve(t, g, me, heart)
	effectstest.PassPriorityAroundTable(t, g)
	q := heartDrawPrompt(g, me.ID)
	if q == nil {
		t.Fatal("the enters trigger's draw asked nothing")
	}
	if q.PayAmount.Max != me.Library.Size() || q.PayAmount.Goal != 1 {
		t.Errorf("question %+v, want 1..%d opening on the top card", *q.PayAmount, me.Library.Size())
	}
	if me.Hand.Size() != hand0 {
		t.Fatal("a card was drawn before the answer")
	}
	if err := g.ResolvePayAmount(q.ID, me.ID, 2); err != nil {
		t.Fatal(err)
	}
	if !me.Hand.Contains(lib[1]) || me.Hand.Size() != hand0+1 {
		t.Fatal("the answer 2 did not draw the second card from the top")
	}

	// A later draw (the sandbox draw) asks again; 1 is the top card.
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatal(err)
	}
	q = heartDrawPrompt(g, me.ID)
	if q == nil {
		t.Fatal("a later draw asked nothing")
	}
	if err := g.ResolvePayAmount(q.ID, me.ID, 1); err != nil {
		t.Fatal(err)
	}
	if !me.Hand.Contains(lib[0]) {
		t.Error("the answer 1 did not draw the top card")
	}
	// Out of range is refused.
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatal(err)
	}
	q = heartDrawPrompt(g, me.ID)
	if q == nil {
		t.Fatal("the third draw asked nothing")
	}
	if err := g.ResolvePayAmount(q.ID, me.ID, me.Library.Size()+1); err == nil {
		t.Error("a position past the bottom was accepted")
	}
	bottom := me.Library.Cards[0].InstanceID
	if err := g.ResolvePayAmount(q.ID, me.ID, me.Library.Size()); err != nil {
		t.Fatal(err)
	}
	if !me.Hand.Contains(bottom) {
		t.Error("the bottom position did not draw the bottom card")
	}

	// An opponent's draw is theirs as usual.
	oppTop := effectstest.LibraryTopIDs(opp, 1)[0]
	g.WithWriteLock(func() { _ = g.DrawNForEffect(opp.ID, 1) })
	if heartDrawPrompt(g, opp.ID) != nil || !opp.Hand.Contains(oppTop) {
		t.Error("an opponent's draw asked, or did not take their top card")
	}

	// Gone from the battlefield, the Heart changes nothing.
	g.WithWriteLock(func() {
		if _, err := g.Battlefield.Remove(heart.InstanceID); err != nil {
			t.Fatal(err)
		}
	})
	top := effectstest.LibraryTopIDs(me, 1)[0]
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatal(err)
	}
	if heartDrawPrompt(g, me.ID) != nil || !me.Hand.Contains(top) {
		t.Error("without the Heart the draw asked, or did not take the top card")
	}
}
