package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestJumpStartDiscardIsPricedAsADiscard pins Config.AltDiscardByCard
// (#7983, alt_cost_discard.go) on judged65's Radical Idea window: a
// jump-start pitching a spare land at 11 lands is priced above passing
// with the switch and below it without. The window itself is still a
// known miss (an opponent's turn wants InstantThreshold).
func TestJumpStartDiscardIsPricedAsADiscard(t *testing.T) {
	var pos *Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-438da013-1639-s1" {
			pos = &p
			break
		}
	}
	if pos == nil {
		t.Fatalf("judged-438da013-1639-s1 is not in %s", strengthDir)
	}
	jump := func(pol *heuristic.Policy) float64 {
		best, found := 0.0, false
		for _, c := range pol.Rank(context.Background(), pos.Input) {
			if strings.HasPrefix(pos.Input.Moves[c.Index].Label, "Cast Radical Idea from graveyard") && (!found || c.Value > best) {
				best, found = c.Value, true
			}
		}
		if !found {
			t.Fatal("no jump-start ranked")
		}
		return best
	}
	cfg := heuristic.DefaultConfig()
	cfg.AltDiscardByCard = false
	if on, off := jump(heuristic.New()), jump(heuristic.NewWithConfig(cfg)); on <= 0 || off >= 0 {
		t.Errorf("the jump-start is %.2f with AltDiscardByCard and %.2f without: want above and below passing", on, off)
	}
}

// TestJumpStartTakesTheEndStepLeftoverBar pins
// Config.LeftoverAltDiscardCasts (#7983, leftover_alt_discard.go): moved
// to the end step before the bot's turn, judged65's jump-start pitching a
// spare land takes LeftoverThreshold, as Thrill of Possibility's discard
// does (#6756), and is cast. Without the switch its land discard keeps it
// at InstantThreshold, and the bot passes into its own turn.
func TestJumpStartTakesTheEndStepLeftoverBar(t *testing.T) {
	in := issue7652Position(t, "judged-438da013-1639-s1").Input
	me := in.View.Turn.PriorityHolder
	if in.View.Turn.NextSeat == nil || *in.View.Turn.NextSeat != me {
		t.Fatal("the bot is not next to take a turn; the test needs the turn before its own")
	}
	in.View.Turn.Step = "end"
	in.View.Turn.Phase = "ending"
	in.View.Turn.Upcoming = nil
	jumped := func(pol *heuristic.Policy) bool {
		d, err := pol.Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return d.Index >= 0 && strings.HasPrefix(in.Moves[d.Index].Label, "Cast Radical Idea from graveyard")
	}
	if !jumped(heuristic.New()) {
		t.Errorf("end step before the bot's turn: passed; want the jump-start pitching a land")
	}
	cfg := heuristic.DefaultConfig()
	cfg.LeftoverAltDiscardCasts = false
	if jumped(heuristic.NewWithConfig(cfg)) {
		t.Errorf("switch off: jump-started; the test no longer shows the old pass")
	}
}
