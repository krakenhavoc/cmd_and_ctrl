package game

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
)

// graveyard_order_prompt_test.go — #5458: "then reorder your graveyard as
// you choose" (Fossil Find). CR 404.2: "Each graveyard is kept in a single
// face-up pile. A player can examine the cards in any graveyard at any time
// but normally can't change their order."

// gopPile seeds `n` cards into p's graveyard, bottom first, and returns
// them bottom first.
func gopPile(p *Player, n int) []uuid.UUID {
	var ids []uuid.UUID
	for i := 0; i < n; i++ {
		c := Card{InstanceID: uuid.New(), Name: "Card", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID}
		p.Graveyard.PushTop(c)
		ids = append(ids, c.InstanceID)
	}
	return ids
}

func gopAsk(t *testing.T, g *Game, p *Player) *PendingChoice {
	t.Helper()
	g.mu.Lock()
	id := g.AskGraveyardOrderForEffect(p.ID, uuid.Nil, "")
	g.mu.Unlock()
	if id == uuid.Nil {
		t.Fatal("nothing was asked")
	}
	_, c := g.findChoiceLocked(id)
	return c
}

// TestGraveyardOrderPutsThePileInTheChosenOrder is the positive case: the
// prompt lists the pile topmost first, and the answer becomes the order,
// its first card on top.
func TestGraveyardOrderPutsThePileInTheChosenOrder(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	ids := gopPile(me, 3) // bottom: ids[0], top: ids[2]
	c := gopAsk(t, g, me)
	if c.Kind != PendingChoiceGraveyardOrder || len(c.ScryCards) != 3 || c.ScryCards[0] != ids[2] || c.ScryCards[2] != ids[0] {
		t.Fatalf("prompt %+v: want the pile topmost first", c)
	}
	if !ChoiceBlocksTable(PendingChoiceGraveyardOrder) {
		t.Error("the prompt does not block the table")
	}
	answer := []uuid.UUID{ids[0], ids[2], ids[1]}
	if err := g.ResolveGraveyardOrder(c.ID, me.ID, answer); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	got := me.Graveyard.Cards
	if got[2].InstanceID != ids[0] || got[1].InstanceID != ids[2] || got[0].InstanceID != ids[1] {
		t.Errorf("pile bottom-first %v %v %v, want %v %v %v", got[0].InstanceID, got[1].InstanceID, got[2].InstanceID, ids[1], ids[2], ids[0])
	}
	if len(g.PendingChoices) != 0 {
		t.Error("the answered prompt is still open")
	}
}

// TestGraveyardOrderRefusesAnIncompleteAnswer is the refusal: an answer
// that omits a card, repeats one, names a stranger, or comes from another
// player is refused and the prompt stays open with the pile unchanged.
func TestGraveyardOrderRefusesAnIncompleteAnswer(t *testing.T) {
	g := newActiveGame(t)
	me, other := g.Seats[0], g.Seats[1]
	ids := gopPile(me, 3)
	c := gopAsk(t, g, me)
	for name, ans := range map[string][]uuid.UUID{
		"omits one":  {ids[0], ids[1]},
		"repeats":    {ids[0], ids[0], ids[1]},
		"a stranger": {ids[0], ids[1], uuid.New()},
	} {
		if err := g.ResolveGraveyardOrder(c.ID, me.ID, ans); !errors.Is(err, ErrInvalidParam) {
			t.Errorf("%s: err = %v, want ErrInvalidParam", name, err)
		}
	}
	if err := g.ResolveGraveyardOrder(c.ID, other.ID, []uuid.UUID{ids[0], ids[1], ids[2]}); !errors.Is(err, ErrNotTheChooser) {
		t.Errorf("another seat: err = %v, want ErrNotTheChooser", err)
	}
	if len(g.PendingChoices) != 1 {
		t.Fatal("a refused answer consumed the prompt")
	}
	for i, id := range ids {
		if me.Graveyard.Cards[i].InstanceID != id {
			t.Fatal("a refused answer moved the pile")
		}
	}
}

// TestGraveyardOrderWithOneCardAsksNothing: one card has one order.
func TestGraveyardOrderWithOneCardAsksNothing(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	gopPile(me, 1)
	g.mu.Lock()
	id := g.AskGraveyardOrderForEffect(me.ID, uuid.Nil, "")
	g.mu.Unlock()
	if id != uuid.Nil || len(g.PendingChoices) != 0 {
		t.Error("asked for the order of a one-card graveyard")
	}
}

// TestGraveyardOrderSurvivesASnapshotRoundTrip: an open prompt is data
// (kind, chooser, pile), so a restored table answers it the same way.
func TestGraveyardOrderSurvivesASnapshotRoundTrip(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	ids := gopPile(me, 2)
	c := gopAsk(t, g, me)
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var back GameSnapshot
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	restored, err := back.RestoreStrict()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if len(restored.PendingChoices) != 1 || restored.PendingChoices[0].Kind != PendingChoiceGraveyardOrder {
		t.Fatalf("restored prompts %+v", restored.PendingChoices)
	}
	if err := restored.ResolveGraveyardOrder(c.ID, me.ID, []uuid.UUID{ids[0], ids[1]}); err != nil {
		t.Fatalf("resolve after restore: %v", err)
	}
	rme := restored.Seats[0]
	if rme.Graveyard.Cards[1].InstanceID != ids[0] {
		t.Error("the restored table did not take the order")
	}
}
