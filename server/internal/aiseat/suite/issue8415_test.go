package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestGraveyardCardToTheLibraryTopIsTheNextDraw (#8415, judged87 `T1-01`,
// seed 8787100 round 7, judged-588aff0b-1117-s0): with six mana in its own
// main phase, Hall of Heliod's Generosity's row that puts Fear of Sleep
// Paralysis on top of the library was priced as a return to hand (+11.80)
// over Demon of Fate's Design (+9.69). Priced as the next draw, the Demon
// is cast.
func TestGraveyardCardToTheLibraryTopIsTheNextDraw(t *testing.T) {
	var pos *Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-588aff0b-1117-s0" {
			pos = &p
			break
		}
	}
	if pos == nil {
		t.Fatalf("judged-588aff0b-1117-s0 is not in %s", strengthDir)
	}
	pick := func(cfg heuristic.Config) Result {
		return Run(context.Background(), []Position{*pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
	}
	if r := pick(heuristic.DefaultConfig()); r.Label != "Cast Demon of Fate's Design" {
		t.Errorf("on: the bot chose %q (%s), want Demon of Fate's Design", r.Label, r.Reason)
	}
	off := heuristic.DefaultConfig()
	off.PriceLibraryTopReturns = false
	if r := pick(off); !strings.HasPrefix(r.Label, "Hall of Heliod's Generosity: {1}{W}") {
		t.Errorf("off: the bot chose %q (%s), want the Hall's row it took in the game", r.Label, r.Reason)
	}
}
