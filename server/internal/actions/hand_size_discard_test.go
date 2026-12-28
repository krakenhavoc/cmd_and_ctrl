package actions

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// hand_size_discard_test.go — the hand-size discard (CR 514.1) asks for
// "enough cards to reduce their hand size to that number". The hand and
// the maximum can both change while the discard is owed, so the number
// owed follows them after every action, and a discard no longer owed
// finishes the cleanup step.

func dispatchJSON(t *testing.T, g *game.Game, ty Type, p uuid.UUID, params any) error {
	t.Helper()
	raw, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	return Dispatch(g, Action{Type: ty, Player: p, Caller: p, Params: raw})
}

func handIDs(p *game.Player, n int) []string {
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, p.Hand.Cards[i].InstanceID.String())
	}
	return out
}

// owingDiscard is a game in seat 0's cleanup step, over owed cards.
func owingDiscard(t *testing.T, owed int) (*game.Game, *game.Player) {
	t.Helper()
	g := newGame(t)
	p := g.Seats[0]
	for g.Turn.Step != game.StepEnd {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	for p.Hand.Size() < game.DefaultMaxHandSize+owed {
		p.Hand.PushTop(game.NewCard("Filler", p.ID))
	}
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatalf("AdvanceStep: %v", err)
	}
	if g.Turn.Step != game.StepCleanup || g.DiscardPending[p.ID] != owed {
		t.Fatalf("setup: at %s, owed %v; want %d", g.Turn.Step, g.DiscardPending, owed)
	}
	return g, p
}

// handToGraveyard moves n cards out of the hand by hand.
func handToGraveyard(t *testing.T, g *game.Game, p *game.Player, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		err := dispatchJSON(t, g, TypeMoveCard, p.ID, map[string]any{
			"src":         map[string]string{"kind": "hand", "owner": p.ID.String()},
			"dst":         map[string]string{"kind": "graveyard", "owner": p.ID.String()},
			"instance_id": p.Hand.Cards[0].InstanceID.String(),
		})
		if err != nil {
			t.Fatalf("move_card: %v", err)
		}
	}
}

// wantOwed checks the number the client is told and the size of every
// answer a bot is offered.
func wantOwed(t *testing.T, g *game.Game, p *game.Player, want int) {
	t.Helper()
	if got := g.DiscardPending[p.ID]; got != want {
		t.Fatalf("owed %d with %d cards in hand, want %d", got, p.Hand.Size(), want)
	}
	moves := legal.EnumerateFor(g, p.ID)
	if len(moves) == 0 {
		t.Fatal("no discard is offered")
	}
	for _, m := range moves {
		var a struct {
			CardIDs []string `json:"card_ids"`
		}
		if err := json.Unmarshal(m.Params, &a); err != nil || m.Type != legal.TypeDiscardSelection || len(a.CardIDs) != want {
			t.Fatalf("offered %s %s, want a discard of %d", m.Type, m.Params, want)
		}
	}
}

func wantTurnOver(t *testing.T, g *game.Game, p *game.Player, hand int) {
	t.Helper()
	if g.Turn.ActiveSeat != 1 || len(g.DiscardPending) != 0 {
		t.Errorf("seat %d's %s, owed %v; want the next turn", g.Turn.ActiveSeat, g.Turn.Step, g.DiscardPending)
	}
	if p.Hand.Size() != hand {
		t.Errorf("%d cards in hand, want %d", p.Hand.Size(), hand)
	}
}

func TestHandSizeDiscardFollowsAHandThatShrinks(t *testing.T) {
	g, p := owingDiscard(t, 5)
	handToGraveyard(t, g, p, 3)
	wantOwed(t, g, p, 2)
	if err := dispatchJSON(t, g, TypeDiscardSelection, p.ID, map[string]any{"card_ids": handIDs(p, 1)}); err == nil {
		t.Error("one card was accepted with two owed")
	}
	if err := dispatchJSON(t, g, TypeDiscardSelection, p.ID, map[string]any{"card_ids": handIDs(p, 2)}); err != nil {
		t.Fatalf("discarding the two owed: %v", err)
	}
	wantTurnOver(t, g, p, 7)
}

func TestHandSizeDiscardNoLongerOwedEndsTheTurn(t *testing.T) {
	g, p := owingDiscard(t, 2)
	handToGraveyard(t, g, p, 1)
	wantOwed(t, g, p, 1)
	handToGraveyard(t, g, p, 1)
	wantTurnOver(t, g, p, 7)
}

func TestHandSizeDiscardFollowsAHandThatGrows(t *testing.T) {
	g, p := owingDiscard(t, 1)
	if err := dispatchJSON(t, g, TypeDrawCard, p.ID, nil); err != nil {
		t.Fatalf("draw_card: %v", err)
	}
	wantOwed(t, g, p, 2)
	if err := dispatchJSON(t, g, TypeDiscardSelection, p.ID, map[string]any{"card_ids": handIDs(p, 2)}); err != nil {
		t.Fatal(err)
	}
	wantTurnOver(t, g, p, 7)
}

func TestHandSizeDiscardFollowsTheMaximum(t *testing.T) {
	g, p := owingDiscard(t, 1)
	set := func(n int) {
		t.Helper()
		if err := dispatchJSON(t, g, TypeSetMaxHandSize, p.ID, map[string]any{"value": n}); err != nil {
			t.Fatalf("set_max_hand_size: %v", err)
		}
	}
	set(5)
	wantOwed(t, g, p, 3)
	set(game.NoMaxHandSize)
	wantTurnOver(t, g, p, 8)
}

// The same card named twice is one card, not two.
func TestHandSizeDiscardRefusesACardNamedTwice(t *testing.T) {
	g, p := owingDiscard(t, 2)
	id := handIDs(p, 1)[0]
	if err := dispatchJSON(t, g, TypeDiscardSelection, p.ID, map[string]any{"card_ids": []string{id, id}}); err == nil {
		t.Errorf("accepted; %d cards left in hand, owed %v", p.Hand.Size(), g.DiscardPending)
	}
	wantOwed(t, g, p, 2)
}

// An undo of the move that shrank the hand puts the number back with it.
func TestHandSizeDiscardAfterAnUndo(t *testing.T) {
	g, p := owingDiscard(t, 5)
	before := g.Clone()
	handToGraveyard(t, g, p, 3)
	g.RestoreFrom(before)
	p = g.Seats[0]
	wantOwed(t, g, p, 5)
	if err := dispatchJSON(t, g, TypeDiscardSelection, p.ID, map[string]any{"card_ids": handIDs(p, 5)}); err != nil {
		t.Fatal(err)
	}
	wantTurnOver(t, g, p, 7)
}
