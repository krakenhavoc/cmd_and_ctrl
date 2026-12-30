package heuristic

import (
	"context"
	"strings"
	"testing"
)

// kill_line_cards_internal_test.go pins #9291 (lethal_search.go): under
// Config.KillPicksBestTarget a kill line is judged with its own cards.
//
// testdata/judged115-akromas-will-modes.json.gz is seed 11500203, turn 8
// (round), seat 3, its first main phase: Aurelia, the Law Above, 6/6 in
// Sword of Fire and Ice and Whispersilk Cloak, against a seat at 12, with
// Akroma's Will in hand and the bot's commander in play, so both modes are
// on offer at the one price. Either kills with 0 to spare. Off, the line
// that read as the better one was the last tried, the single mode, since a
// line was compared before its pieces were set.
func TestKillLineKeepsTheBetterMoveOfACard(t *testing.T) {
	in := loadTestdataInput(t, "testdata/judged115-akromas-will-modes.json.gz")
	chose := func(on bool) string {
		cfg := DefaultConfig()
		cfg.KillPicksBestTarget = on
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(d.Reason, "lethal line: Akroma's Will") {
			t.Fatalf("switch %v: reason %q, want the kill line", on, d.Reason)
		}
		return in.Moves[d.Index].Label
	}
	both := "Cast Akroma's Will (Creatures you control gain flying, vigilance, and double strike until end of turn; Creatures you control gain lifelink, indestructible, and protection from each color until end of turn)"
	if got := chose(false); got == both {
		t.Fatal("KillPicksBestTarget off already casts both modes; the test shows nothing")
	}
	if got := chose(true); got != both {
		t.Errorf("chose %q, want both modes", got)
	}
}

// betterLine's last test is the number of cards: a line of one card beats
// one of two that kills as much with as much to spare.
func TestBetterLineCountsTheCandidatesCards(t *testing.T) {
	one := lethalPlan{kills: 1, pieces: []*killPiece{{}}}
	two := lethalPlan{kills: 1, pieces: []*killPiece{{}, {}}}
	if betterLine(two, one) || !betterLine(one, two) {
		t.Error("the shorter line is not the better one")
	}
	if betterLine(one, one) {
		t.Error("a line reads as better than its equal")
	}
	// Then the scorer's price of the moves, so a tie doesn't go by the
	// order the cards were found in (others-only-d638d5c8-1379-s3).
	cheap := lethalPlan{kills: 1, pieces: []*killPiece{{value: 1}}}
	dear := lethalPlan{kills: 1, pieces: []*killPiece{{value: 2}}}
	if !betterLine(dear, cheap) || betterLine(cheap, dear) {
		t.Error("the higher-priced line is not the better one")
	}
}
