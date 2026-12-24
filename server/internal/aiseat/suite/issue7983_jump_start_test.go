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
