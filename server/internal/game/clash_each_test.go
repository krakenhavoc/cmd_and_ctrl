package game

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// clash_each_test.go — "clash with each opponent" (GAP9 seam S9-17,
// Clash Me Outside, #6479): one clash among every player, CR 701.30.

var (
	clashEachToldIDs    []uuid.UUID
	clashEachToldAmount = -1
	clashEachTold       = RegisterTail("test/clash-each-told", func(_ *Game, o TailOutcome) error {
		clashEachToldIDs, clashEachToldAmount = o.IDs, o.Amount
		return nil
	})
)

// TestClashWithEachOpponentIsOneClashWithOneWinner — every player still
// in the game reveals; the decisions go round in APNAP order, each told
// what the earlier ones did; the highest card wins (CR 701.30d) and the
// tail is told the winner and their card.
func TestClashWithEachOpponentIsOneClashWithOneWinner(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	n := len(g.Seats)
	seat := func(i int) *Player { return g.Seats[(g.Turn.ActiveSeat+i)%n] }
	clashTestTop(seat(0), "One", "{U}")
	high := clashTestTop(seat(1), "Four", "{3}{U}")
	for i := 2; i < n; i++ {
		clashTestTop(seat(i), "Two", "{1}{U}")
	}
	clashEachToldIDs, clashEachToldAmount = nil, -1
	g.WithWriteLock(func() {
		if err := g.ClashWithEachOpponentForEffect(uuid.Nil, seat(0).ID, KeyedTail{Ref: clashEachTold, Player: seat(0).ID}); err != nil {
			t.Fatalf("ClashWithEachOpponentForEffect: %v", err)
		}
	})
	for i := range n {
		open := clashTestPrompts(g)
		if len(open) != 1 || open[0].Chooser != seat(i).ID {
			t.Fatalf("decision %d is not seat %d's alone (%d open)", i, i, len(open))
		}
		if i > 0 && !strings.Contains(open[0].Reason, "on the bottom") {
			t.Errorf("decision %d does not say what the earlier clashers did: %q", i, open[0].Reason)
		}
		// Round-trip: the prompt's data rebuilds the run.
		run, asking, ok := clashRunFrom(OptionPicked{Carry: open[0].OptionCarry, Nums: open[0].PickNums})
		if !ok || asking != i || len(run.players) != n || !run.each || run.winner != 1 {
			t.Fatalf("decision %d's data reads back as %+v asking %d ok %v", i, run, asking, ok)
		}
		if err := g.ResolveOptionPick(open[0].ID, seat(i).ID, 1); err != nil {
			t.Fatalf("ResolveOptionPick: %v", err)
		}
	}
	if w := clashTestWinners(g); len(w) != 1 || w[0] != seat(1).ID {
		t.Fatalf("winners %v, want seat 1 alone", w)
	}
	if clashEachToldAmount != 0 || len(clashEachToldIDs) != 2 || clashEachToldIDs[0] != seat(1).ID || clashEachToldIDs[1] != high {
		t.Errorf("the tail was told %v / %d, want the winner and their card, and that its player lost", clashEachToldIDs, clashEachToldAmount)
	}
	clashed := 0
	for _, ev := range g.Events {
		if ev.Kind == EventClashed {
			clashed++
		}
	}
	if clashed != n {
		t.Errorf("%d clashed events, want %d", clashed, n)
	}
	if p := seat(1); p.Library.Cards[0].InstanceID != high {
		t.Error("the winner's card was not put on the bottom")
	}
}

// TestClashWithEachOpponentTieHasNoWinner — two cards tied for the
// highest: nobody's is higher than all others (CR 701.30d).
func TestClashWithEachOpponentTieHasNoWinner(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	n := len(g.Seats)
	seat := func(i int) *Player { return g.Seats[(g.Turn.ActiveSeat+i)%n] }
	clashTestTop(seat(0), "Three", "{2}{U}")
	clashTestTop(seat(1), "Also Three", "{1}{U}{U}")
	for i := 2; i < n; i++ {
		clashTestTop(seat(i), "Zero", "")
	}
	clashEachToldIDs, clashEachToldAmount = []uuid.UUID{uuid.New()}, -1
	g.WithWriteLock(func() {
		if err := g.ClashWithEachOpponentForEffect(uuid.Nil, seat(0).ID, KeyedTail{Ref: clashEachTold, Player: seat(0).ID}); err != nil {
			t.Fatalf("ClashWithEachOpponentForEffect: %v", err)
		}
	})
	for range n {
		open := clashTestPrompts(g)
		if len(open) != 1 {
			t.Fatalf("%d questions open", len(open))
		}
		if err := g.ResolveOptionPick(open[0].ID, open[0].Chooser, 0); err != nil {
			t.Fatalf("ResolveOptionPick: %v", err)
		}
	}
	if w := clashTestWinners(g); len(w) != 0 {
		t.Fatalf("winners %v on a tie", w)
	}
	if clashEachToldAmount != 0 || len(clashEachToldIDs) != 0 {
		t.Errorf("the tail was told %v / %d, want nobody", clashEachToldIDs, clashEachToldAmount)
	}
}

// TestClashWithEachOpponentLeavesOutAPlayerWhoLeft — a player who has
// left the game is not an opponent to clash with (CR 800.4a), and a
// clash with nobody left to clash with runs the rest of the card with no
// winner.
func TestClashWithEachOpponentLeavesOutAPlayerWhoLeft(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	n := len(g.Seats)
	seat := func(i int) *Player { return g.Seats[(g.Turn.ActiveSeat+i)%n] }
	for i := range n {
		clashTestTop(seat(i), "One", "{U}")
	}
	seat(2).Eliminated = true
	clashEachToldIDs, clashEachToldAmount = nil, -1
	g.WithWriteLock(func() {
		if err := g.ClashWithEachOpponentForEffect(uuid.Nil, seat(0).ID, KeyedTail{Ref: clashEachTold, Player: seat(0).ID}); err != nil {
			t.Fatalf("ClashWithEachOpponentForEffect: %v", err)
		}
	})
	asked := map[uuid.UUID]bool{}
	for range n {
		open := clashTestPrompts(g)
		if len(open) == 0 {
			break
		}
		asked[open[0].Chooser] = true
		if err := g.ResolveOptionPick(open[0].ID, open[0].Chooser, 0); err != nil {
			t.Fatalf("ResolveOptionPick: %v", err)
		}
	}
	if len(asked) != n-1 || asked[seat(2).ID] {
		t.Errorf("asked %d players (the one who left: %v), want the %d still in the game", len(asked), asked[seat(2).ID], n-1)
	}
	if clashEachToldAmount != 0 || len(clashEachToldIDs) != 0 {
		t.Errorf("a four-way tie told %v / %d, want nobody", clashEachToldIDs, clashEachToldAmount)
	}

	// Alone at the table: no clash, and the card goes on.
	g2 := newActiveGame(t)
	g2.Seats[1].Eliminated = true
	clashEachToldIDs, clashEachToldAmount = []uuid.UUID{uuid.New()}, -1
	g2.WithWriteLock(func() {
		if err := g2.ClashWithEachOpponentForEffect(uuid.Nil, g2.Seats[0].ID, KeyedTail{Ref: clashEachTold, Player: g2.Seats[0].ID}); err != nil {
			t.Fatalf("ClashWithEachOpponentForEffect: %v", err)
		}
	})
	if len(clashTestPrompts(g2)) != 0 || clashEachToldAmount != 0 || len(clashEachToldIDs) != 0 {
		t.Error("a clash with no opponent asked a question or named a winner")
	}
}
