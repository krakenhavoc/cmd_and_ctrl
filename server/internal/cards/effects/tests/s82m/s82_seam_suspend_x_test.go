package testss82m

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_suspend_x_test.go — Aeon Chronicler (#5537): "Suspend X—{X}{3}{U}.
// X can't be 0." through the real special action, its exile draw trigger
// and its hand-size power and toughness.

const seamAeonChronicler = "a1399cb8-f22a-487e-b539-2db47b09a790"

func TestSeamAeonChroniclerIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, seamAeonChronicler, "Aeon Chronicler")
	sa := effectstest.SuspendOf(seamAeonChronicler)
	if sa == nil || !sa.CountersFromX || sa.Cost != "{X}{3}{U}" || sa.Label != "Suspend X—{X}{3}{U}" {
		t.Fatalf("suspend offer %+v, want Suspend X—{X}{3}{U}", sa)
	}
}

func TestSeamAeonChroniclerSuspendsWithXTimeCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.HandCardFull(me, "Aeon Chronicler", "Creature — Avatar", "{3}{U}{U}", seamAeonChronicler, []string{"U"})
	effectstest.FloatMana(t, g, me, "{U}{U}{U}{U}{U}{U}")
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true}); !errors.Is(err, game.ErrInvalidParam) {
		t.Errorf("suspend for X=0 = %v, want ErrInvalidParam (X can't be 0)", err)
	}
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true, XValue: 3}); err == nil {
		t.Fatal("suspend for X=3 paid {3}{3}{U} out of six mana")
	}
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true, XValue: 2}); err != nil {
		t.Fatalf("suspend for X=2: %v", err)
	}
	if !effectstest.InExile(g, id) {
		t.Fatal("Aeon Chronicler is not in exile")
	}
	if n := effectstest.CounterCountInExile(g, id, game.CounterTime); n != 2 {
		t.Errorf("time counters = %d, want the chosen 2", n)
	}
	if got := me.ManaPool.Total(); got != 0 {
		t.Errorf("%d mana left, want 0: X=2 costs {2}{3}{U}", got)
	}
}

func TestSeamAeonChroniclerDrawsPerTimeCounterRemovedInExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	for range 4 {
		effectstest.PushLibraryCard(me, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
	}
	id := uuid.New()
	g.Exile.PushTop(game.Card{InstanceID: id, Name: "Aeon Chronicler", TypeLine: "Creature — Avatar", ManaCost: "{3}{U}{U}",
		OracleID: seamAeonChronicler, Owner: me.ID, Controller: me.ID})
	effectstest.PutCounters(t, g, id, game.CounterTime, 4)
	before := len(me.Hand.Cards)
	effectstest.CrRemove(t, g, id, game.CounterTime, 2)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards) - before; got != 2 {
		t.Errorf("drew %d cards for two time counters removed, want 2", got)
	}
}

func TestSeamAeonChroniclerIsAsBigAsYourHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Aeon Chronicler", TypeLine: "Creature — Avatar", OracleID: seamAeonChronicler,
		Owner: me.ID, Controller: me.ID,
	})
	size := func() (int, int) {
		c := effectstest.ApaLive(g, id)
		return c.PowerForComparison(), c.CurrentToughness()
	}
	n := me.Hand.Size()
	if p, tough := size(); p != n || tough != n {
		t.Fatalf("Aeon Chronicler is %d/%d with %d cards in hand", p, tough, n)
	}
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("DrawCard: %v", err)
	}
	if p, tough := size(); p != n+1 || tough != n+1 {
		t.Errorf("Aeon Chronicler is %d/%d after a draw, want %d/%d", p, tough, n+1, n+1)
	}
	_ = effects.CompletenessFull
}
