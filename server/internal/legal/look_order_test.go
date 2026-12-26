package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #8264: a look that takes two of seven (Dig Through Time) has 21 pairs,
// and MaxExpansionPerSource offered the first twelve in reveal order, so a
// pair holding the last card revealed was never offered. Options.OrderSearch
// ranks a look at the seat's own library as it ranks a search; a hand pick,
// or a seat without the hook, keeps the engine's order.
func TestLookOffersPairsWithTheBestCard(t *testing.T) {
	g := newTable(t)
	me := g.Seats[0]
	me.Library.Cards = nil
	var ids []uuid.UUID
	for i := range 7 {
		c := game.Card{Name: "Card " + string(rune('A'+i)), TypeLine: "Sorcery"}
		c.InstanceID, c.Owner, c.Controller = uuid.New(), me.ID, me.ID
		me.Library.PushTop(c)
		ids = append(ids, c.InstanceID)
	}
	g.WithWriteLock(func() {
		g.QueueChooseCardsForEffect(chooseCardsHooked(game.ChooseCardsPrompt{
			Chooser:  me.ID,
			Question: "Dig Through Time — put two into your hand",
			Cards:    ids,
			Min:      2,
			Max:      2,
		}, func(*game.Game, []uuid.UUID) error { return nil }, nil))
	})
	best := ids[len(ids)-1]
	offered := func(opts legal.Options) (pairs int, withBest int) {
		for _, m := range legal.EnumerateForWithOptions(g, me.ID, opts) {
			if m.Kind != legal.KindChoice {
				continue
			}
			pairs++
			for _, id := range pickedCardIDs(t, m) {
				if id == best {
					withBest++
				}
			}
		}
		return pairs, withBest
	}
	n, plain := offered(legal.Options{})
	if n >= 21 || plain == len(ids)-1 {
		t.Fatalf("setup: the cap should cut the 21 pairs and some pairs with the last card; offered %d, %d with it", n, plain)
	}
	order := func(c legal.TargetCandidate) float64 {
		if c.ID == best {
			return 1
		}
		return 0
	}
	m, ranked := offered(legal.Options{OrderSearch: order})
	if ranked != len(ids)-1 {
		t.Errorf("with the hook, %d of the offered pairs hold the best card, want all %d of its pairs", ranked, len(ids)-1)
	}
	if m != n {
		t.Errorf("the hook changed how many pairs are offered: %d, want %d", m, n)
	}
}

// A choose_cards over the seat's hand is not a look: the search hook does
// not reorder it.
func TestLookOrderLeavesAHandPickAlone(t *testing.T) {
	g := newTable(t)
	me := g.Seats[0]
	cards := handOf(me, 3)
	g.WithWriteLock(func() {
		g.QueueChooseCardsForEffect(chooseCardsHooked(game.ChooseCardsPrompt{
			Chooser: me.ID, Question: "choose two", Cards: cards, Min: 2, Max: 2, Zone: game.ZoneHand,
		}, func(*game.Game, []uuid.UUID) error { return nil }, nil))
	})
	last := cards[len(cards)-1]
	plain := labels(legal.EnumerateFor(g, me.ID))
	got := labels(legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderSearch: func(c legal.TargetCandidate) float64 {
		if c.ID == last {
			return 1
		}
		return 0
	}}))
	if len(plain) != len(got) {
		t.Fatalf("%v vs %v", plain, got)
	}
	for i := range plain {
		if plain[i] != got[i] {
			t.Errorf("a hand pick was reordered: %v, want %v", got, plain)
			break
		}
	}
}
