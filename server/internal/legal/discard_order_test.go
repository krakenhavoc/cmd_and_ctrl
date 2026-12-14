package legal_test

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #6592: a discard of three from ten is capped at twelve subsets, spent
// in hand order, so without an order every subset held the same two
// cards. Options.OrderDiscard puts the cheapest cards first: the first
// subset offered is the three the seat prices lowest, and with no hook
// the list is what it always was.
func TestCleanupDiscardOffersTheCheapestSubsetFirst(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	price := map[uuid.UUID]float64{}
	names := map[uuid.UUID]string{}
	for i := 0; i < 10; i++ {
		name := fmt.Sprintf("Card %d", i)
		id := handCard(active, creature(name, "{1}", 1, 1))
		// Cards 7, 8 and 9 are the ones the seat would miss least.
		price[id] = float64(10 - i)
		names[id] = name
	}
	advanceTo(t, g, game.StepEnd)
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatal(err)
	}
	if n := g.DiscardPending[active.ID]; n != 3 {
		t.Fatalf("want a discard of 3 owed, got %d", n)
	}
	subset := func(m legal.Move) string {
		var out []string
		for _, id := range discardIDs(t, m) {
			out = append(out, names[id])
		}
		sort.Strings(out)
		return strings.Join(out, ", ")
	}

	plain := legal.EnumerateFor(g, active.ID)
	if len(plain) != 12 {
		t.Fatalf("want 12 capped discard moves, got %d", len(plain))
	}
	for _, m := range plain {
		if subset(m) == "Card 7, Card 8, Card 9" {
			t.Fatalf("without a hook the cap should not reach the hand's last three; got %s", subset(m))
		}
	}

	ordered := legal.EnumerateForWithOptions(g, active.ID, legal.Options{
		OrderDiscard: func(c legal.TargetCandidate) float64 { return price[c.ID] },
	})
	if len(ordered) != 12 {
		t.Fatalf("want 12 capped discard moves with the hook, got %d", len(ordered))
	}
	if got := subset(ordered[0]); got != "Card 7, Card 8, Card 9" {
		t.Errorf("first subset offered = %s, want the three cheapest (Card 7, Card 8, Card 9)", got)
	}
}

func discardIDs(t *testing.T, m legal.Move) []uuid.UUID {
	t.Helper()
	var p struct {
		CardIDs []string `json:"card_ids"`
	}
	if err := json.Unmarshal(m.Params, &p); err != nil {
		t.Fatal(err)
	}
	var out []uuid.UUID
	for _, s := range p.CardIDs {
		out = append(out, uuid.MustParse(s))
	}
	return out
}
