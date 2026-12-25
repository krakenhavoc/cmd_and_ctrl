package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestMissionBriefing7150WithItsSurveilDeclared is judged37's window, where
// the bot passed after combat with {U}{U} open, Mission Briefing in hand and
// Mirko and Dimir Spybug out. The frozen view predates what the catalog now
// declares on the three cards, so as captured it stays a known miss. With
// what the server sends for them now
// (TestSurveilDeclarationsMatchTheOracleText pins the catalog's side) the bot
// casts it.
func TestMissionBriefing7150WithItsSurveilDeclared(t *testing.T) {
	// A private copy: loadStrength's positions are shared.
	pos, err := LoadFile(loadIDs(t, "judged-5581fc41-1075-s0")[0].path)
	if err != nil {
		t.Fatal(err)
	}
	stamped := 0
	bf := pos.Input.View.Battlefield.Cards
	for i := range bf {
		for j := range bf[i].AbilityRows {
			switch r := &bf[i].AbilityRows[j]; {
			case bf[i].Name == "Mirko, Obsessive Theorist" && r.Label == "Put a +1/+1 counter on Mirko",
				bf[i].Name == "Dimir Spybug" && r.Label == "Put a +1/+1 counter on this creature":
				r.Purpose = &protocol.PurposeView{Fires: "you_surveil", SourceCounters: 1}
				stamped++
			}
		}
	}
	for i := range pos.Input.View.Seats {
		hand := pos.Input.View.Seats[i].Hand.Cards
		for j := range hand {
			if hand[j].Name == "Mission Briefing" && hand[j].Purpose != nil {
				hand[j].Purpose.Surveil = 2
				stamped++
			}
		}
	}
	if stamped != 3 {
		t.Fatalf("stamped %d declarations, want 3", stamped)
	}
	for _, r := range Run(context.Background(), []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.SurveilGrowsBoard = false
	for _, r := range Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Error("with SurveilGrowsBoard off it still agrees; the growth is not what fixes it")
		}
	}
}

// TestBElannaWaitsForTheLastEndStep7150 is why judged-2cef1910-1484-s1 stays
// a known miss. The mana the bot leaves open after combat is not lost: in the
// last opponent's end step it activates B'Elanna Torres, Scrapper, who then
// untaps before she could block, and until then she blocks and Ionize is
// open. Tapping early for a counter is what #5083's arena lost games to
// (heuristic/source_counter.go).
func TestBElannaWaitsForTheLastEndStep7150(t *testing.T) {
	pos, err := LoadFile(loadIDs(t, "judged-2cef1910-1484-s1")[0].path)
	if err != nil {
		t.Fatal(err)
	}
	v := &pos.Input.View
	me := v.Turn.ActiveSeat
	last := (me + len(v.Seats) - 1) % len(v.Seats)
	for v.Seats[last].Life <= 0 {
		last = (last + len(v.Seats) - 1) % len(v.Seats)
	}
	v.Turn.ActiveSeat, v.Turn.NextSeat, v.Turn.Phase, v.Turn.Step, v.Turn.Upcoming = last, &me, "ending", "end", nil
	d, err := heuristic.New().Decide(context.Background(), pos.Input)
	if err != nil {
		t.Fatal(err)
	}
	if got := pos.Input.Moves[d.Index].Label; !strings.HasPrefix(got, "B'Elanna Torres, Scrapper: {2}, {T}") {
		t.Errorf("in the end step before its turn the bot chose %q (%s), want B'Elanna's row", got, d.Reason)
	}
}
