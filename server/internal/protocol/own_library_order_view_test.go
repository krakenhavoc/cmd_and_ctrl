package protocol

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A card keeps its instance ID through a shuffle, so the owner's own
// frame must not carry their library in its real order.

func bigLibraryGame(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := game.NewGame()
	for i := range 2 {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i+1), uuid.Nil)}
		for j := range 40 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d", j+1), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g, g.Seats[0]
}

func realLibraryOrder(p *game.Player) []string {
	var ids []string
	for _, c := range p.Library.Cards {
		ids = append(ids, c.InstanceID.String())
	}
	return ids
}

func ownLibrary(g *game.Game, p *game.Player) []CardView {
	return ViewOfGameFor(g, p.ID.String()).Seats[0].Library.Cards
}

func cardIDs(cards []CardView) []string {
	var ids []string
	for _, c := range cards {
		ids = append(ids, c.InstanceID)
	}
	return ids
}

func TestOwnLibraryDoesNotShowItsOrderAfterAShuffle(t *testing.T) {
	g, me := bigLibraryGame(t)

	// The hand goes into the library: seven cards whose IDs were seen.
	g.WithWriteLock(func() {
		me.Library.Cards = append(me.Library.Cards, me.Hand.Cards...)
		me.Hand.Cards = nil
	})
	var frames, orders [][]string
	for range 2 {
		if err := g.ShuffleLibrary(me.ID); err != nil {
			t.Fatalf("ShuffleLibrary: %v", err)
		}
		cards := ownLibrary(g, me)
		for _, c := range cards {
			if c.KnownByYou || c.Name != "" {
				t.Fatalf("a shuffled card is still known: %+v", c)
			}
		}
		frames = append(frames, cardIDs(cards))
		orders = append(orders, realLibraryOrder(me))
	}
	if slices.Equal(orders[0], orders[1]) {
		t.Fatal("setup: two shuffles gave the same order")
	}
	if !slices.Equal(frames[0], frames[1]) {
		t.Error("the owner's frame changed with the shuffle, so it shows the order")
	}
	slices.Sort(orders[0])
	if !slices.Equal(frames[0], orders[0]) {
		t.Error("the frame does not hold exactly the library's cards")
	}
}

func TestOwnLibraryKeepsAKnownCardInItsRealPlace(t *testing.T) {
	g, me := bigLibraryGame(t)
	top, deep := len(me.Library.Cards)-1, 5
	g.WithWriteLock(func() {
		for _, i := range []int{top, deep} {
			c := &me.Library.Cards[i]
			if c.KnownBy == nil {
				c.KnownBy = map[uuid.UUID]bool{}
			}
			c.KnownBy[me.ID] = true
		}
	})
	cards := ownLibrary(g, me)
	order := realLibraryOrder(me)
	if len(cards) != len(order) {
		t.Fatalf("frame holds %d cards, library %d", len(cards), len(order))
	}
	for i, c := range cards {
		if known := i == top || i == deep; c.KnownByYou != known {
			t.Errorf("card %d known_by_you = %v, want %v", i, c.KnownByYou, known)
		} else if known && (c.InstanceID != order[i] || c.Name == "") {
			t.Errorf("known card %d is not the card really there", i)
		}
	}
}

// ADR 0247 amendment 4 (#8625) reads what the seat knows of its library
// off this view: after a scry the bottomed card is at the bottom by name
// and the kept one on top, to that seat alone, and a shuffle forgets both.
func TestAScryLeavesTheSeatKnowingBothEnds(t *testing.T) {
	g, me := bigLibraryGame(t)
	top := len(me.Library.Cards) - 1
	keep, down := me.Library.Cards[top], me.Library.Cards[top-1]
	g.WithWriteLock(func() { g.ScryKeyedForEffect(me.ID, uuid.Nil, 2, game.KeyedTail{}) })
	if len(g.PendingChoices) != 1 {
		t.Fatalf("setup: %d prompts open, want the scry", len(g.PendingChoices))
	}
	if err := g.ResolveScry(g.PendingChoices[0].ID, me.ID, []uuid.UUID{down.InstanceID}, []uuid.UUID{keep.InstanceID}); err != nil {
		t.Fatalf("ResolveScry: %v", err)
	}
	cards := ownLibrary(g, me)
	for i, c := range cards {
		want := map[int]string{0: down.Name, top: keep.Name}[i]
		if c.Name != want || c.KnownByYou != (want != "") {
			t.Errorf("card %d is %q (known %v), want %q", i, c.Name, c.KnownByYou, want)
		}
	}
	for _, c := range ViewOfGameFor(g, g.Seats[1].ID.String()).Seats[0].Library.Cards {
		if c.Name != "" {
			t.Errorf("the opponent's view names %q in the library", c.Name)
		}
	}
	if err := g.ShuffleLibrary(me.ID); err != nil {
		t.Fatalf("ShuffleLibrary: %v", err)
	}
	for i, c := range ownLibrary(g, me) {
		if c.Name != "" || c.KnownByYou {
			t.Errorf("card %d is still %q after a shuffle", i, c.Name)
		}
	}
}
