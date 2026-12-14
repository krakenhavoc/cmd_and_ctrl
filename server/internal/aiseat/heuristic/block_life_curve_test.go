package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_life_curve_test.go pins #6570's block pricing: a desperate
// block's saved damage is worth at least its place on the life curve
// at the total combat leaves (Config.BlockLifeCurve).

// TestDesperateBlockKeepsTheMostLife is a curated game's death, cut
// down: the defender on 10 facing exactly 10 (a 3/2, a 5/5 flier and
// two 1/1 fliers), its one blocker a 2/2 flier with three keywords. At a
// flat 2.0 a point, chumping the 5/5 (saving 5, losing the 2/2) scored
// below blocking a 1/1 (saving 1, killing it for free). The seat blocked
// the Spirit, ended combat on 1 and died to a one-point drain. On the
// curve the five points from 10 down to 5 are worth far more than the
// one point that keeps it off 0.
func TestDesperateBlockKeepsTheMostLife(t *testing.T) {
	atks := []protocol.CardView{
		creature(cardID(20), 1, "Midnight Reaper", 3, 2, attacking(0)),
		creature(cardID(21), 1, "Kokusho", 5, 5, keywords("flying"), attacking(0)),
		creature(cardID(22), 1, "Spirit", 1, 1, keywords("flying"), attacking(0)),
		creature(cardID(23), 1, "Spirit", 1, 1, keywords("flying"), attacking(0)),
	}
	mine := []protocol.CardView{creature(cardID(1), 0, "Familiar", 2, 2, keywords("flying", "hexproof", "haste"))}
	in := blockBoard(t, newSeat(0, withLife(10)), mine, atks)

	if got, why := blockedOn(t, in, nil); !strings.Contains(got, cardID(21)) {
		t.Fatalf("blocked %q (%s); want the chump on the 5/5", got, why)
	}
	got, why := blockedOn(t, in, func(c *heuristic.Config) { c.BlockLifeCurve = false })
	if !strings.Contains(got, cardID(22)) && !strings.Contains(got, cardID(23)) {
		t.Fatalf("flat price: blocked %q (%s); want the old block on a 1/1", got, why)
	}
}

// blockedOn decides the board and reports the chosen block's params (""
// for none) and why.
func blockedOn(t *testing.T, in aiseat.Input, tweak func(*heuristic.Config)) (string, string) {
	t.Helper()
	d := decideWith(t, in, tweak)
	if d.Index < 0 || in.Moves[d.Index].Kind != legal.KindBlock {
		return "", d.Reason
	}
	return string(in.Moves[d.Index].Params), d.Reason
}

// TestBlockLifeCurveLeavesHighLifeAlone: at 30 facing 5 the block is not
// desperate, and the curve changes nothing. No chump of a 2/2 into a 5/5.
func TestBlockLifeCurveLeavesHighLifeAlone(t *testing.T) {
	atks := []protocol.CardView{creature(cardID(21), 1, "Ogre", 5, 5, attacking(0))}
	mine := []protocol.CardView{creature(cardID(1), 0, "Bear", 2, 2)}
	in := blockBoard(t, newSeat(0, withLife(30)), mine, atks)
	if got, why := blockedOn(t, in, nil); got != "" {
		t.Fatalf("blocked %q (%s); want no chump at 30 life", got, why)
	}
}
