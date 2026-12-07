package game

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

// commander_starting_life_test.go — S8-14 (#6479): a player's own starting
// life total (CR 103.4), a commander's "your starting life total is
// increased by N", and the deck minimum "cards over the minimum" reads.

const (
	s814LifeCommander  = "test-s814-life-commander"
	s814Proclamation   = "test-s814-proclamation"
	s814PlainCommander = "test-s814-plain"
)

func s814Catalog(t *testing.T) {
	t.Helper()
	withCatalogDefs(t, map[string]*CardDef{
		s814LifeCommander:  {Pregame: &ConspiracyPregame{CommanderMonoColor: "W", StartingLifeAdd: 10}},
		s814Proclamation:   {Pregame: &ConspiracyPregame{MinDeckSizeReduction: 5}},
		s814PlainCommander: {},
	})
}

// s814Game starts a two-seat game; seat 0's commander carries `key` with
// colour identity `identity`, and seat 0's deck has `extra` more cards.
func s814Game(t *testing.T, key string, identity []string, extra int, side ...Card) *Game {
	t.Helper()
	g := NewGame()
	for i := range 2 {
		deck := buildTestDeck(fmt.Sprintf("Commander %d", i+1))
		if i == 0 {
			deck[0].OracleID = key
			deck[0].ColorIdentity = identity
			for j := range extra {
				deck = append(deck, NewCard(fmt.Sprintf("Extra %d", j+1), deck[0].Owner))
			}
			deck = append(deck, side...)
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(3, 4))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g
}

// Mono Eminence: a mono-white deck starts at 50 and that is its starting
// life total; the opponent's stays the table's.
func TestS814CommanderAddsToTheStartingLifeTotal(t *testing.T) {
	s814Catalog(t)
	g := s814Game(t, s814LifeCommander, []string{"W"}, 0)
	me, opp := g.Seats[0], g.Seats[1]
	if me.Life != StartingLife+10 || me.StartingLife != StartingLife+10 {
		t.Errorf("mono-white: life %d, starting %d; want %d", me.Life, me.StartingLife, StartingLife+10)
	}
	if opp.Life != StartingLife || opp.StartingLife != StartingLife {
		t.Errorf("opponent: life %d, starting %d; want %d", opp.Life, opp.StartingLife, StartingLife)
	}
}

// The colour condition: a two-colour deck adds nothing, and nor does a
// commander with no rule.
func TestS814CommanderLifeNeedsTheColourCondition(t *testing.T) {
	s814Catalog(t)
	for _, tc := range []struct {
		key      string
		identity []string
	}{
		{s814LifeCommander, []string{"W", "B"}},
		{s814LifeCommander, []string{"U"}},
		{s814PlainCommander, []string{"W"}},
	} {
		g := s814Game(t, tc.key, tc.identity, 0)
		if me := g.Seats[0]; me.Life != StartingLife || me.StartingLife != StartingLife {
			t.Errorf("%s %v: life %d, starting %d; want %d", tc.key, tc.identity, me.Life, me.StartingLife, StartingLife)
		}
	}
}

// The table's own starting life is the base it adds to.
func TestS814CommanderLifeAddsToTheTablesTotal(t *testing.T) {
	s814Catalog(t)
	g := NewGame()
	life := 30
	if err := g.UpdateSettings(g.ID, SettingsPatch{StartingLife: &life}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	for i := range 2 {
		deck := buildTestDeck(fmt.Sprintf("Commander %d", i+1))
		if i == 0 {
			deck[0].OracleID, deck[0].ColorIdentity = s814LifeCommander, []string{"W"}
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(3, 4))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if me := g.Seats[0]; me.StartingLife != 40 {
		t.Errorf("starting life %d at a 30-life table, want 40", me.StartingLife)
	}
}

// The starting life total survives a snapshot round trip.
func TestS814StartingLifeSurvivesASnapshot(t *testing.T) {
	s814Catalog(t)
	g := s814Game(t, s814LifeCommander, []string{"W"}, 0)
	_, r := roundTrip(t, g)
	if got := r.Seats[0].StartingLife; got != StartingLife+10 {
		t.Errorf("restored starting life %d, want %d", got, StartingLife+10)
	}
}

// Owner answer Q22 (a): cards over the minimum is the starting deck less the
// format's 100, the commanders coming off both sides; a face-up conspiracy
// that lowers the minimum lowers it here too.
func TestS814StartingLibraryOverTheMinimum(t *testing.T) {
	s814Catalog(t)
	g := s814Game(t, s814PlainCommander, []string{"W"}, 13)
	var over, opp, minimum int
	g.ReadSnapshot(func() {
		over = g.StartingLibraryOverMinimumOf(g.Seats[0].ID)
		opp = g.StartingLibraryOverMinimumOf(g.Seats[1].ID)
		minimum = g.MinimumDeckSizeOf(g.Seats[0].ID)
	})
	if over != 13 || opp != 0 || minimum != 100 {
		t.Errorf("over %d / %d, minimum %d; want 13 / 0, 100", over, opp, minimum)
	}

	proc := sbCard("Proclamation", "Conspiracy")
	proc.OracleID = s814Proclamation
	g = s814Game(t, s814PlainCommander, []string{"W"}, 8, proc)
	g.ReadSnapshot(func() {
		over = g.StartingLibraryOverMinimumOf(g.Seats[0].ID)
		minimum = g.MinimumDeckSizeOf(g.Seats[0].ID)
	})
	if minimum != 95 || over != 13 {
		t.Errorf("with a proclamation: minimum %d, over %d; want 95 and 13", minimum, over)
	}
}
