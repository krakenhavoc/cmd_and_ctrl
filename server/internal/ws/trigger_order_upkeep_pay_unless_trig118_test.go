package ws

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_upkeep_pay_unless_trig118_test.go — #9282 (trig118). An
// upkeep "sacrifice this unless you pay <mana>" (Nicol Bolas, Haazda Shield
// Mate, Stasis and the rest of effects.UpkeepPayUnless's plain rows) was a
// closure, so every upkeep batch beside it asked "The game can't yet
// compare Nicol Bolas's trigger with the others". It now declares the
// payment and the sacrifice, at a four-seat table where the other seats'
// "each upkeep" triggers go on the stack after the active player's
// (CR 101.4, 603.3b).

const (
	trig118Bolas     = "e26bf6a9-b31c-4bc0-b55b-c01f2f69be6b"
	trig118Haazda    = "49b689a3-9197-4a04-a62f-218b245d6e23"
	trig118Fountain  = "df024c55-c008-48ec-a1a5-02ce336e3de6"
	trig118Ram       = "5a20113c-7ea8-4edf-af9f-148ccd326a88"
	trig118Arena     = "ee579a32-a048-4335-b966-231ba731cdea"
	trig118Ophiomanc = "55eca80c-dcd8-4c2f-aa0f-fb0aec7b80f7"
)

// trig118Table is a four-seat game with every seat kept, and the seat whose
// upkeep comes next.
func trig118Table(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := game.NewGame()
	for i := range 4 {
		deck := make([]game.Card, 0, 30)
		for j := range 30 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d", j+1), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(118, 118))); err != nil {
		t.Fatal(err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	return g, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// trig118ToUpkeep passes the turn, which walks the next seat to its upkeep.
func trig118ToUpkeep(t *testing.T, g *game.Game) {
	t.Helper()
	if err := g.PassTurn(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4 && g.Turn.Step != game.StepUpkeep; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	if g.Turn.Step != game.StepUpkeep {
		t.Fatalf("step %v, want the upkeep", g.Turn.Step)
	}
}

// trig118Stack is the stack, bottom to top.
func trig118Stack(g *game.Game) []protocol.StackItemView {
	return protocol.ViewOfGame(g).StackItems
}

// trig118Settle declines every pay-unless (the controller has no mana) and
// passes until the stack is empty.
func trig118Settle(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 40; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			if c.Kind != game.PendingChoicePayUnless {
				t.Fatalf("unexpected %q prompt (%s)", c.Kind, c.Reason)
			}
			if err := g.ResolvePayUnless(c.ID, c.Chooser, false); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if len(g.StackMeta) == 0 && len(g.PendingTriggers) == 0 {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("the stack didn't empty")
}

func TestUpkeepSacrificeUnlessPaidBesideALifeGainAsksNothing(t *testing.T) {
	usePrintedText(t)
	for _, c := range []struct {
		name, oracle, partner, partnerOracle, partnerType string
	}{
		{"Nicol Bolas", trig118Bolas, "Fountain of Renewal", trig118Fountain, "Artifact"},
		// Written out in its card file, not through the shared helper.
		{"Haazda Shield Mate", trig118Haazda, "Nyx-Fleece Ram", trig118Ram, "Enchantment Creature — Sheep"},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, me := trig118Table(t)
			presortPermanent(t, g, me, c.name, "Creature", c.oracle, 2, 2)
			presortPermanent(t, g, me, c.partner, c.partnerType, c.partnerOracle, 0, 4)
			// Two other seats each have an "each upkeep" trigger, one item
			// apiece, so nobody is asked anything.
			for _, k := range []int{2, 3} {
				opp := g.Seats[(g.Turn.ActiveSeat+k)%len(g.Seats)]
				presortPermanent(t, g, opp, "Ophiomancer", "Creature — Human Shaman", trig118Ophiomanc, 2, 2)
			}
			trig118ToUpkeep(t, g)
			for _, pc := range g.PendingChoices {
				if pc.Kind == game.PendingChoiceTriggerOrder {
					t.Fatalf("%s was asked to order %d triggers: %q", pc.Chooser, len(pc.TriggerOrderIDs), pc.TriggerOrderWhy)
				}
			}
			// CR 603.3b: the active player's triggers go on the stack first
			// and the other seats' after, in turn order, so the last seat's
			// Snake resolves first.
			stack := trig118Stack(g)
			if len(stack) != 4 {
				t.Fatalf("stack %+v, want my two triggers and two Ophiomancers", stack)
			}
			want := []uuid.UUID{me.ID, me.ID,
				g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)].ID}
			for i, it := range stack {
				if it.Controller != want[i].String() {
					t.Fatalf("stack item %d (%q) is %s's, want %s's", i, it.Label, it.Controller, want[i])
				}
				if i >= 2 && !strings.HasPrefix(it.Label, "Ophiomancer") {
					t.Fatalf("stack item %d is %q, want an Ophiomancer", i, it.Label)
				}
			}
			trig118Settle(t, g)
			if n := controlsNamed(g, me, c.name); n != 0 {
				t.Errorf("%s is still on the battlefield after the payment was declined", c.name)
			}
			if me.Life != 41 {
				t.Errorf("life %d, want 40 + 1", me.Life)
			}
		})
	}
}

// The order still shows where the payment is decided after another
// trigger shows its controller a card (ADR 0018's #7821 amendment).
func TestUpkeepSacrificeUnlessPaidBesideADrawStillAsks(t *testing.T) {
	usePrintedText(t)
	g, me := trig118Table(t)
	presortPermanent(t, g, me, "Nicol Bolas", "Creature", trig118Bolas, 7, 7)
	presortPermanent(t, g, me, "Phyrexian Arena", "Enchantment", trig118Arena, 0, 0)
	trig118ToUpkeep(t, g)
	p := triggerOrderPromptOf(g, me.ID)
	if p == nil {
		t.Fatal("Nicol Bolas beside Phyrexian Arena's draw didn't ask")
	}
	if strings.Contains(p.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked as undescribed: %q", p.TriggerOrderWhy)
	}
}
