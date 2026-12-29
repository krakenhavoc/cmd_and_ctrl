package game

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
)

// #9982: at an Emperor table the redistribute-life suggestion swaps with
// the highest-total opponent, never a teammate. Teams don't share life
// there (CR 809.7), and a team loses with its emperor (CR 809.5b), so a
// general offered their own emperor's total was offered the wrong answer.
func TestRedistributeLifeSuggestionSkipsATeammateAtEmperor(t *testing.T) {
	g := newEmperorGame(t)
	g.mu.Lock()
	defer g.mu.Unlock()
	// Seats 0–2 are team 1 and seat 1 its emperor (ADR 0250 §2).
	general, emperor := g.Seats[0], g.Seats[1]
	if !g.AreTeammates(general.ID, emperor.ID) {
		t.Fatal("seats 0 and 1 are not teammates")
	}
	lives := []int{10, 40, 15, 30, 20, 25}
	players := make([]uuid.UUID, len(g.Seats))
	for i, p := range g.Seats {
		p.Life = lives[i]
		players[i] = p.ID
	}
	got := g.redistributeLifeSuggestionLocked(general.ID, players)
	want := append([]uuid.UUID(nil), players...)
	want[0], want[3] = players[3], players[0]
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("suggestion %v, want the general to take seat 3's 30 (the highest opponent), not their emperor's 40", got)
		}
	}

	// Only a teammate is higher: nothing is suggested.
	for _, p := range g.Seats {
		if g.IsOpponent(general.ID, p.ID) {
			p.Life = 5
		}
	}
	got = g.redistributeLifeSuggestionLocked(general.ID, players)
	for i := range players {
		if got[i] != players[i] {
			t.Fatalf("suggestion %v, want the identity when only a teammate's total is higher", got)
		}
	}
}

// At a free-for-all table every other player is an opponent: the
// suggestion still takes the highest total at the table (#5537).
func TestRedistributeLifeSuggestionTakesTheHighestAtAFreeForAll(t *testing.T) {
	g := NewGame()
	for i := range MaxPlayers {
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), buildTestDeck("C")); err != nil {
			t.Fatal(err)
		}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	lives := []int{10, 40, 15, 30}
	players := make([]uuid.UUID, len(g.Seats))
	for i, p := range g.Seats {
		p.Life = lives[i]
		players[i] = p.ID
	}
	got := g.redistributeLifeSuggestionLocked(players[0], players)
	if got[0] != players[1] || got[1] != players[0] || got[2] != players[2] || got[3] != players[3] {
		t.Fatalf("suggestion %v, want seat 0 to take seat 1's 40", got)
	}
}
