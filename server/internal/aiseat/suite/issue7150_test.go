package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestRefreshedPositions7150 is three of #7150's windows whose frozen views
// were given, additively, what the catalog now declares: Trostani's populate,
// Frantic Search's refunds_lands with Talrand's you_cast row, and Mission
// Briefing's surveil with the you_surveil rows of Mirko and Dimir Spybug. The
// switch that reads each declaration is what makes the bot take the play.
func TestRefreshedPositions7150(t *testing.T) {
	for id, off := range map[string]func(*heuristic.Config){
		"judged-4ae450d6-1318-s3": func(c *heuristic.Config) { c.PricePopulateProliferate = false },
		"judged-f4392d75-2282-s3": func(c *heuristic.Config) { c.RefundedDrawNow = false },
		"judged-5581fc41-1075-s0": func(c *heuristic.Config) { c.SurveilGrowsBoard = false },
	} {
		pos := loadIDs(t, id)
		for _, r := range Run(context.Background(), pos, heuristic.New(), RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s: today's heuristic chose %q (%s)", id, r.Label, r.Reason)
			}
		}
		cfg := heuristic.DefaultConfig()
		off(&cfg)
		for _, r := range Run(context.Background(), pos, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: still agrees with its switch off; the declaration is not what fixes it", id)
			}
		}
	}
}

// TestBElannaWaitsForTheLastEndStep7150 is why judged-2cef1910-1484-s1 also
// accepts a pass (owner decision, 2026-12-25). The mana the bot leaves open after combat is not lost: in the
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
