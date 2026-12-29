package botarena

import (
	"math"
	"strings"
	"testing"
)

// choiceAt builds an attacker from `from` at `to` over opts, with each
// position's untapped creatures and life.
func choiceAt(from, to int, opts []int, untapped, life []int) AttackChoice {
	return AttackChoice{From: from, To: to, Opts: opts, Power: 2, Untapped: untapped, Life: life}
}

// TestChoiceMatchedReadsZeroWhenTheWatchedSeatDrawsWhatItsBoardDraws: the
// watched seat is the only open seat, and open seats elsewhere draw every
// attacker too. Against even it reads high, against the matched board 0.
func TestChoiceMatchedReadsZeroWhenTheWatchedSeatDrawsWhatItsBoardDraws(t *testing.T) {
	open := []int{0, 2, 2, 2}
	life := []int{40, 40, 40, 40}
	var g1, g2 choiceGame
	g1.wpos, g2.wpos = 0, 0
	for i := 0; i < 10; i++ {
		// Seats 1–3 attack the open watched seat 0 over two blocked ones.
		for _, from := range []int{1, 2, 3} {
			var opts []int
			for o := 0; o < 4; o++ {
				if o != from {
					opts = append(opts, o)
				}
			}
			g1.choices = append(g1.choices, choiceAt(from, 0, opts, open, life))
		}
		// In another game seat 2 is open (not watched): it draws every
		// attacker that can reach it, so an open seat's rate is 1.
		g2.choices = append(g2.choices, choiceAt(1, 2, []int{2, 3}, []int{2, 2, 0, 2}, life))
		g2.choices = append(g2.choices, choiceAt(3, 2, []int{1, 2}, []int{2, 2, 0, 2}, life))
	}
	c := summarizeChoices([]choiceGame{g1, g2})
	if c.Attackers != 30 || c.Picked != 30 {
		t.Fatalf("attackers %d picked %d, want 30 / 30", c.Attackers, c.Picked)
	}
	if math.Abs(c.ExcessEven-100*(1-1.0/3)) > 1e-9 {
		t.Errorf("excess over even %.2f, want %.2f", c.ExcessEven, 100*(1-1.0/3))
	}
	if math.Abs(c.ExcessMatched) > 1e-9 {
		t.Errorf("excess over matched %.2f, want 0: an open seat elsewhere draws every attacker too", c.ExcessMatched)
	}
	if c.OpenWatched != 1 {
		t.Errorf("open watched %.2f, want 1", c.OpenWatched)
	}
	var b strings.Builder
	writeChoice(&b, c)
	if !strings.Contains(b.String(), "| 30 | 30 (100.0%)") {
		t.Errorf("markdown:\n%s", b.String())
	}
}

// TestChoiceMatchedReadsThePileOnOnTheSameBoard: every seat shows the same
// board, the other seats' attackers split over the non-watched seats
// evenly, and all go at the watched one when it is offered.
func TestChoiceMatchedReadsThePileOnOnTheSameBoard(t *testing.T) {
	same := []int{1, 1, 1, 1}
	life := []int{20, 20, 20, 20}
	var games []choiceGame
	for gi := 0; gi < 4; gi++ {
		g := choiceGame{wpos: 0}
		for i := 0; i < 6; i++ {
			// Offered the watched seat: always at it.
			g.choices = append(g.choices, choiceAt(1, 0, []int{0, 2, 3}, same, life))
			// Not offered it (seat 0 can't be attacked by this one):
			// half at seat 2, half at seat 3.
			g.choices = append(g.choices, choiceAt(1, 2+i%2, []int{2, 3}, same, life))
		}
		games = append(games, g)
	}
	c := summarizeChoices(games)
	// The non-watched options picked: 24 of 48 offers in the 2-way
	// choices plus 0 of 48 in the 3-way ones = 0.25. Each 3-way choice
	// then expects 1/3 at the watched seat (equal rates).
	if c.Attackers != 24 || c.Picked != 24 {
		t.Fatalf("attackers %d picked %d, want 24 / 24", c.Attackers, c.Picked)
	}
	want := 100 * (1 - 1.0/3)
	if math.Abs(c.ExcessMatched-want) > 1e-9 {
		t.Errorf("excess over matched %.2f, want %.2f", c.ExcessMatched, want)
	}
	if c.ExcessMatchedHalf != 0 {
		t.Errorf("half-width %.2f, want 0: every game is the same", c.ExcessMatchedHalf)
	}
}

// TestChoiceSkipsTheWatchedSeatsOwnAttackers: the watched seat's own
// attackers are no choice about it.
func TestChoiceSkipsTheWatchedSeatsOwnAttackers(t *testing.T) {
	g := choiceGame{wpos: 0, choices: []AttackChoice{choiceAt(0, 1, []int{1, 2, 3}, []int{0, 0, 0, 0}, []int{9, 9, 9, 9})}}
	if c := summarizeChoices([]choiceGame{g}); c.Attackers != 0 {
		t.Fatalf("attackers %d, want 0", c.Attackers)
	}
}

// TestChoiceReasonKeyFoldsToThePlan: a planeswalker's name and a race's
// card are folded away.
func TestChoiceReasonKeyFoldsToThePlan(t *testing.T) {
	for in, want := range map[string]string{
		"attack planeswalker: kills Grist, the Hunger Tide, undefended": "attack planeswalker",
		"the race's swing is declared; Ms. Bumbleflower":                "the race's swing is declared",
		"two-turn race": "two-turn race",
	} {
		if got := choiceReasonKey(in); got != want {
			t.Errorf("choiceReasonKey(%q) = %q, want %q", in, got, want)
		}
	}
}
