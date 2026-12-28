package testsg

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// hand_size_discard_prompts_test.go — the hand-size discard (CR 514.1)
// while something else is asked, or a player leaves.

func sendDiscard(t *testing.T, g *game.Game, p uuid.UUID, ids ...uuid.UUID) error {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"card_ids": ids})
	if err != nil {
		t.Fatal(err)
	}
	return actions.Dispatch(g, actions.Action{Type: actions.TypeDiscardSelection, Player: p, Caller: p, Params: raw})
}

// oweAtCleanup is seat 0's cleanup step with `over` cards too many.
func oweAtCleanup(t *testing.T, g *game.Game, over int) *game.Player {
	t.Helper()
	p := g.Seats[0]
	effectstest.AdvanceToEndStepOf(t, g, 0)
	p.Hand.Cards = nil
	for range 7 + over {
		c := game.NewCard("Filler", p.ID)
		c.TypeLine, c.Controller = "Sorcery", p.ID
		p.Hand.PushTop(c)
	}
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatalf("AdvanceStep: %v", err)
	}
	return p
}

// A discard waiting on a replacement order is not made twice, and a card
// drawn meanwhile is still over the maximum once it lands.
func TestAPausedHandSizeDiscardIsFinishedBeforeAnother(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.SeedOrderProbes(g, g.Seats[0].ID, effectstest.GraveyardOrderProbeOracles, "Graveyard Order Probe")
	p := oweAtCleanup(t, g, 1)
	if g.DiscardPending[p.ID] != 1 {
		t.Fatalf("setup: owed %v", g.DiscardPending)
	}
	// The order probes watch a card of this name.
	p.Hand.Cards[0].Name, p.Hand.Cards[1].Name = "Needle", "Needle"
	first, second := p.Hand.Cards[0].InstanceID, p.Hand.Cards[1].InstanceID
	if err := sendDiscard(t, g, p.ID, first); err != nil {
		t.Fatalf("the first discard: %v", err)
	}
	if len(g.PendingChoices) != 1 || g.PendingChoices[0].Kind != game.PendingChoiceReplacementOrder {
		t.Fatalf("pending choices %+v, want the order of the two replacements", g.PendingChoices)
	}
	if err := sendDiscard(t, g, p.ID, second); err == nil {
		t.Error("a second discard was accepted while the first waits on its prompt")
	}
	if n := len(g.PendingChoices); n != 1 {
		t.Fatalf("%d prompts open, want the first discard's alone", n)
	}
	if err := actions.Dispatch(g, actions.Action{Type: actions.TypeDrawCard, Player: p.ID, Caller: p.ID}); err != nil {
		t.Fatalf("draw_card: %v", err)
	}
	effectstest.AnswerExileOrder(t, g)
	if g.Turn.ActiveSeat != 0 || g.DiscardPending[p.ID] != 1 || p.Hand.Size() != 8 {
		t.Fatalf("seat %d, owed %v with %d in hand; want one still owed", g.Turn.ActiveSeat, g.DiscardPending, p.Hand.Size())
	}
	if err := sendDiscard(t, g, p.ID, second); err != nil {
		t.Fatalf("the discard still owed: %v", err)
	}
	effectstest.AnswerExileOrder(t, g)
	if g.Turn.ActiveSeat != 1 || p.Hand.Size() != 7 {
		t.Errorf("seat %d, %d in hand; want the next turn and seven", g.Turn.ActiveSeat, p.Hand.Size())
	}
}

// Jin-Gitaxias, Core Augur's "Each opponent's maximum hand size is
// reduced by seven" ends when its controller leaves the game.
func TestJinGitaxiasLeavingShrinksTheHandSizeDiscard(t *testing.T) {
	for _, tc := range []struct {
		name       string
		over, left int
	}{
		{"some still owed", 2, 2},
		{"nothing still owed", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.PushCatalogPermanent(g, g.Seats[2].ID, "Jin-Gitaxias, Core Augur", "Legendary Creature — Phyrexian Praetor", effectstest.MhJinGitaxiasOracle, false)
			p := oweAtCleanup(t, g, tc.over)
			if g.DiscardPending[p.ID] != 7+tc.over {
				t.Fatalf("setup: owed %v, want %d", g.DiscardPending, 7+tc.over)
			}
			if err := actions.Dispatch(g, actions.Action{Type: actions.TypeConcede, Player: g.Seats[2].ID, Caller: g.Seats[2].ID}); err != nil {
				t.Fatalf("concede: %v", err)
			}
			if g.DiscardPending[p.ID] != tc.left {
				t.Errorf("owed %v, want %d", g.DiscardPending, tc.left)
			}
			if over := g.Turn.ActiveSeat == 1; over != (tc.left == 0) {
				t.Errorf("seat %d's %s with %d owed", g.Turn.ActiveSeat, g.Turn.Step, tc.left)
			}
		})
	}
}

// The player who owes the discard leaves: their turn ends and nobody
// owes anything.
func TestThePlayerOwingAHandSizeDiscardLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	p := oweAtCleanup(t, g, 2)
	if err := actions.Dispatch(g, actions.Action{Type: actions.TypeConcede, Player: p.ID, Caller: p.ID}); err != nil {
		t.Fatalf("concede: %v", err)
	}
	if g.Turn.ActiveSeat != 1 || len(g.DiscardPending) != 0 {
		t.Errorf("seat %d's %s, owed %v; want seat 1's turn", g.Turn.ActiveSeat, g.Turn.Step, g.DiscardPending)
	}
}
