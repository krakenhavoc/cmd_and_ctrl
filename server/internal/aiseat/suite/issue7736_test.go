package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestKillEquipsHaste7736Window pins judged-bbcc57bb-1742-s3 (#7736,
// Config.KillEquipsHaste): Kami of Whispered Hopes and Swiftfoot Boots,
// equipped, make a 5/5 that swings beside Grumgully for exactly
// heuristic00's 9.
//
// Its frozen view predates two things the server sends now: Kami's
// extra_plus_one_counters and the Boots' equip_cost. The test stamps
// both, and nothing else, on the hand cards; as captured the position
// stays a known miss. It passes today and is missed with the switch off.
func TestKillEquipsHaste7736Window(t *testing.T) {
	const id = "judged-bbcc57bb-1742-s3"
	ctx := context.Background()
	found := false
	for _, shared := range loadStrength(t) {
		if shared.ID != id {
			continue
		}
		found = true
		pos, err := LoadFile(shared.path)
		if err != nil {
			t.Fatal(err)
		}
		if n := stamp7736(&pos); n != 2 {
			t.Fatalf("%s: stamped %d cards, want 2", pos.ID, n)
		}
		for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
			}
		}
		cfg := heuristic.DefaultConfig()
		cfg.KillEquipsHaste = false
		for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: passes with the switch off; the switch is not what fixes it", r.ID)
			}
		}
	}
	if !found {
		t.Fatalf("%s not found in %s", id, strengthDir)
	}
}

// stamp7736 adds Kami's and the Boots' new purposes to the hand cards of
// the frozen view, and reports how many it stamped.
func stamp7736(p *Position) int {
	n := 0
	for i := range p.Input.View.Seats {
		cs := p.Input.View.Seats[i].Hand.Cards
		for j := range cs {
			switch cs[j].Name {
			case "Kami of Whispered Hopes":
				cs[j].Purpose = &protocol.PurposeView{ExtraPlusOneCounters: 1}
				n++
			case "Swiftfoot Boots":
				cs[j].Purpose = &protocol.PurposeView{EquipCost: "{1}"}
				n++
			}
		}
	}
	return n
}
