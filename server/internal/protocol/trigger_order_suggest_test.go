package protocol

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_suggest_test.go — #6689: a player's "Order your
// triggers" prompt arrives pre-sorted by the rules the bot orders its own
// batches with (#6676), so one click accepts a sensible order.

// queueLabelledTriggerOrder queues a trigger_order prompt for seat 0 over
// pending triggers with these labels, in collected order, and returns
// their IDs.
func queueLabelledTriggerOrder(t *testing.T, g *game.Game, labels ...string) (*game.Player, []uuid.UUID) {
	t.Helper()
	me := g.Seats[0]
	ids := make([]uuid.UUID, len(labels))
	g.WithWriteLock(func() {
		for i, l := range labels {
			ids[i] = uuid.New()
			g.PendingTriggers = append(g.PendingTriggers, &game.StackItem{
				ID:           ids[i],
				Kind:         game.StackItemTriggered,
				Controller:   me.ID,
				SourceCardID: uuid.New(),
				Label:        l,
			})
		}
		g.QueueChoiceForEffect(game.PendingChoice{
			Kind:            game.PendingChoiceTriggerOrder,
			Chooser:         me.ID,
			Count:           len(ids),
			Reason:          "Order your triggers",
			TriggerOrderIDs: ids,
		})
	})
	return me, ids
}

func suggestedIDs(ids ...uuid.UUID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}

// A scry resolves before the draw it improves, though the draw was
// collected second (and so would resolve first if the batch were left in
// collected order).
func TestTriggerOrderSuggestedPutsTheScryBeforeTheDraw(t *testing.T) {
	g := newTwoSeatGame(t)
	me, ids := queueLabelledTriggerOrder(t, g,
		"Temple of Mystery — scry 1",
		"Tatyova, Benthic Druid — gain 1 life and draw a card (landfall)",
	)
	ch := choiceFor(t, FilterViewFor(ViewOfGame(g), me.ID.String()), string(game.PendingChoiceTriggerOrder))
	want := suggestedIDs(ids[0], ids[1])
	if !reflect.DeepEqual(ch.TriggerOrderSuggested, want) {
		t.Fatalf("suggested = %v, want the scry first %v", ch.TriggerOrderSuggested, want)
	}
	if ch.TriggerOrderSuggestedWhy == "" {
		t.Error("a sorted suggestion carries no reason")
	}
}

// At 1 life, the life gain resolves before City of Brass's damage.
func TestTriggerOrderSuggestedGainsLifeBeforeLethalDamage(t *testing.T) {
	g := newTwoSeatGame(t)
	g.WithWriteLock(func() { g.Seats[0].Life = 1 })
	me, ids := queueLabelledTriggerOrder(t, g,
		"Y'shtola — you gain 2 life",
		"City of Brass — City of Brass deals 1 damage to you",
	)
	ch := choiceFor(t, FilterViewFor(ViewOfGame(g), me.ID.String()), string(game.PendingChoiceTriggerOrder))
	want := suggestedIDs(ids[0], ids[1])
	if !reflect.DeepEqual(ch.TriggerOrderSuggested, want) {
		t.Fatalf("suggested = %v, want the life gain first %v", ch.TriggerOrderSuggested, want)
	}
}

// A batch the rules cannot read is suggested in the order a skipped batch
// takes (the last collected resolves first), with no reason, so the
// one-click answer is the "Auto-order" answer of before.
func TestTriggerOrderSuggestedKeepsTheSkipOrderWhenNothingApplies(t *testing.T) {
	g := newTwoSeatGame(t)
	me, ids := queueLabelledTriggerOrder(t, g,
		"Purphoros — 2 damage to each opponent",
		"Impact Tremors — 1 damage to each opponent",
		"Witty Roastmaster — 1 damage to each opponent",
	)
	ch := choiceFor(t, FilterViewFor(ViewOfGame(g), me.ID.String()), string(game.PendingChoiceTriggerOrder))
	want := suggestedIDs(ids[2], ids[1], ids[0])
	if !reflect.DeepEqual(ch.TriggerOrderSuggested, want) {
		t.Fatalf("suggested = %v, want the skip order %v", ch.TriggerOrderSuggested, want)
	}
	if ch.TriggerOrderSuggestedWhy != "" {
		t.Errorf("an unsorted suggestion carries a reason %q", ch.TriggerOrderSuggestedWhy)
	}
	raw, err := json.Marshal(ch)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"trigger_order_suggested":[`) {
		t.Errorf("the suggestion is not on the wire: %s", raw)
	}
}

// Every other kind carries no suggestion.
func TestTriggerOrderSuggestedIsOnlyOnTriggerOrderPrompts(t *testing.T) {
	g := newTwoSeatGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		g.QueueChoiceForEffect(game.PendingChoice{
			Kind:       game.PendingChoiceDiscardFromHand,
			Chooser:    me.ID,
			FromPlayer: me.ID,
			Count:      1,
			Reason:     "discard a card",
		})
	})
	ch := choiceFor(t, FilterViewFor(ViewOfGame(g), me.ID.String()), string(game.PendingChoiceDiscardFromHand))
	if ch.TriggerOrderSuggested != nil {
		t.Errorf("a discard prompt carries %v", ch.TriggerOrderSuggested)
	}
}

// The ordering is the best by the pairwise rules: a token maker and a
// counter maker resolve before what counts the board and reads power,
// whatever order they were collected in.
func TestSuggestTriggerOrderSortsAWholeBatch(t *testing.T) {
	traits := []TriggerTraits{
		{CountsBoard: true},                       // 0: "creatures you control get +1/+1"
		{ReadsPower: true},                        // 1: draws equal to its power
		{MakesTokens: true, MakesCreatures: true}, // 2
		{MakesCounters: true},                     // 3
	}
	got, sorted := SuggestTriggerOrder(traits, 40)
	if !sorted {
		t.Fatal("not sorted")
	}
	pos := make(map[int]int)
	for i, x := range got {
		pos[x] = i
	}
	if pos[2] > pos[0] || pos[3] > pos[1] {
		t.Errorf("order %v: makers must resolve before what reads them", got)
	}
}
