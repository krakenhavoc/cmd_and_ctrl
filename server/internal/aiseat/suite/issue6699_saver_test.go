package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestReturnPricesSaver6699 pins #6699's judged-aa250e96-1445-s1: a
// "return a permanent card with mana value 3 or less" pick takes Mother of
// Runes, whose {T} protection keeps Sun Titan out of the opponents'
// removal from the next turn, over Esper Sentinel and Knight of the White
// Orchid. With Config.ReturnPricesSaver off, Mother is priced as a bare
// 1/1 and the bot returns Esper Sentinel again.
func TestReturnPricesSaver6699(t *testing.T) {
	pos := loadIDs(t, "judged-aa250e96-1445-s1")
	if len(pos) != 1 {
		t.Fatalf("found %d positions", len(pos))
	}
	if r := Run(context.Background(), pos, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
	}
	off := heuristic.DefaultConfig()
	off.ReturnPricesSaver = false
	if r := Run(context.Background(), pos, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("agrees with ReturnPricesSaver off too; the switch is not what fixes it")
	}
}
