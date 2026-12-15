package heuristic

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// The reserve's arithmetic (#6596, holdup.go): Fact or Fiction (sure,
// 1.20 for four) and Counterspell (0.69 at a chance of 0.66, for two).
func TestHoldValueOfAReserve(t *testing.T) {
	fof := holdCard{card: &protocol.CardView{InstanceID: "fof", Name: "Fact or Fiction"}, cost: parseManaCost("{3}{U}", 0), kind: holdSure, value: 1.2, chance: 1}
	cs := holdCard{card: &protocol.CardView{InstanceID: "cs", Name: "Counterspell"}, cost: parseManaCost("{U}{U}", 0), kind: holdCounter, value: 1.05, chance: 0.66}
	holds := []holdCard{fof, cs}
	anchors := holdAnchors(holds)
	if len(anchors) != 3 {
		t.Fatalf("got %d reserves, want each card's and the two together", len(anchors))
	}
	for _, tc := range []struct {
		a    holdAnchor
		want float64
	}{
		// Two mana: only the counterspell fits.
		{anchors[1], 0.66 * 1.05},
		// Four: Fact or Fiction, or the counterspell in its place, which
		// adds less than the draw it displaces.
		{anchors[0], 1.2},
		// Six: both.
		{anchors[2], 1.2 + 0.66*1.05},
	} {
		if got := holdValue(tc.a, holds); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%s (%d mana): %.3f, want %.3f", tc.a.name(), tc.a.cost.total(), got, tc.want)
		}
	}
	if got := anchors[2].name(); got != "Fact or Fiction and Counterspell" {
		t.Errorf("combined reserve named %q", got)
	}
}
