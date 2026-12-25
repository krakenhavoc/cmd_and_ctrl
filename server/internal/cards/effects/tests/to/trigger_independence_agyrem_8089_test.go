package teststo

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_agyrem_8089_test.go — #8089: Agyrem's two death
// rows ("return the white creature to the battlefield", "return the
// nonwhite creature to its owner's hand", each at the beginning of the
// next end step) declared no footprint, so a wipe under it asked for the
// order of triggers that each only schedule a delayed return of their own
// card (seed 4501000 T6: an 11-trigger prompt).

var agyrem8089 = effectstest.PlaneFixture{Oracle: "38f84e55-049c-441e-b4e2-1e207ab5dbe5", Name: "Agyrem", TypeLine: "Plane — Ravnica"}

func agyremCreature(g *game.Game, owner uuid.UUID, name string, colors ...string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
		Colors: colors, Owner: owner, Controller: owner,
	})
}

// agyremWipe puts Zulaport Cutthroat (black) beside two white and two
// nonwhite creatures across two players and destroys all five at once:
// five Agyrem triggers (two white, three nonwhite) beside three Zulaport
// drains (it sees its own death and the two other creatures of mine), all
// controlled by the planar controller.
func agyremWipe(t *testing.T, g *game.Game, me, opp *game.Player) (white, nonwhite []uuid.UUID) {
	t.Helper()
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	zulaport := effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
	white = []uuid.UUID{agyremCreature(g, me.ID, "White Mine", "W"), agyremCreature(g, opp.ID, "White Theirs", "W")}
	nonwhite = []uuid.UUID{zulaport, agyremCreature(g, me.ID, "Green Mine", "G"), agyremCreature(g, opp.ID, "Red Theirs", "R")}
	ids := append(append([]uuid.UUID(nil), white...), nonwhite...)
	g.WithWriteLock(func() {
		if n := g.DestroyPermanentsForEffect(ids); n != len(ids) {
			t.Fatalf("destroyed %d, want %d", n, len(ids))
		}
	})
	g.RunStateChecksForTest()
	return white, nonwhite
}

func TestAgyremReturnsAfterAWipeDoNotAsk(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, agyrem8089)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	white, nonwhite := agyremWipe(t, g, me, opp)
	if ch := effectstest.TriggerOrderPromptFor(g, me.ID); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	if n := effectstest.ItemsFromPlane(g, effectstest.PlaneID(g, agyrem8089.Oracle)); n != 5 {
		t.Fatalf("%d Agyrem triggers on the stack, want 5", n)
	}
	life := opp.Life
	delayed := len(g.DelayedTriggers)
	agyremResolveStack(t, g)
	if opp.Life != life-3 {
		t.Errorf("the opponent is at %d, want %d after three Zulaport drains", opp.Life, life-3)
	}
	if got := len(g.DelayedTriggers) - delayed; got != 5 {
		t.Fatalf("%d delayed returns waiting, want 5", got)
	}
	effectstest.AdvanceToEndStep(t, g)
	// The returns are ordered on their own at the end step; this test is
	// about the deaths, so any order will do.
	for i := 0; i < 12 && !(effectstest.StackFullyEmpty(g) && len(g.PendingChoices) == 0); i++ {
		if ch := effectstest.TriggerOrderPromptFor(g, me.ID); ch != nil {
			if err := g.ResolveTriggerOrder(ch.ID, me.ID, ch.TriggerOrderIDs); err != nil {
				t.Fatalf("ordering the end-step returns: %v", err)
			}
			continue
		}
		agyremResolveStack(t, g)
	}
	for _, id := range white {
		if !g.Battlefield.Contains(id) {
			t.Errorf("white creature %v was not returned to the battlefield", id)
		}
	}
	for _, id := range nonwhite {
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			t.Fatalf("card %v is gone", id)
		}
		if owner := g.PlayerByIDForEffect(c.Owner); owner == nil || !owner.Hand.Contains(id) {
			t.Errorf("nonwhite creature %v is not in its owner's hand", id)
		}
	}
}

// An opponent the drain could take out of the game owns a card a return
// is scheduled for: if they leave first, their card leaves with them (CR
// 800.4a), so the order shows and the prompt stays.
func TestAgyremReturnsStillAskWhenTheOwnerCanBeEliminated(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, agyrem8089)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	opp.Life = 1
	agyremWipe(t, g, me, opp)
	ch := effectstest.TriggerOrderPromptFor(g, me.ID)
	if ch == nil {
		t.Fatal("no prompt, want one")
	}
	t.Logf("%q", ch.TriggerOrderWhy)
}

// agyremResolveStack passes priority until the stack is empty or a choice
// is waiting.
func agyremResolveStack(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 200 && !effectstest.StackFullyEmpty(g); i++ {
		if err := g.PassPriority(); err != nil {
			if errors.Is(err, game.ErrChoicePending) {
				return
			}
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if !effectstest.StackFullyEmpty(g) {
		t.Fatalf("the stack did not empty: %d items, %d choices", len(g.Stack.Cards), len(g.PendingChoices))
	}
}
