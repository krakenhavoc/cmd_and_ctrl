package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestDyingSaverTapsToLive (#8485, bot176): Mother of Runes blocked, the
// block priced "saved by a grant", and her own protection was then charged
// as a lost home blocker ("taps blockers it needs at home", −107 at seed
// 1763000 seq 1416, −9.70 at 1763008 seq 1166), so the bot passed and she
// died in the block. With Config.TapSpendsDyingCreatures the bot gives her
// the protection; with it off it passes again.
func TestDyingSaverTapsToLive(t *testing.T) {
	ids := []string{"judged-925f2b69-1416-s0", "judged-a784aff6-1166-s0"}
	byID := map[string]Position{}
	for _, p := range loadStrength(t) {
		byID[p.ID] = p
	}
	off := heuristic.DefaultConfig()
	off.TapSpendsDyingCreatures = false
	for _, id := range ids {
		pos, ok := byID[id]
		if !ok {
			t.Fatalf("%s is not in %s", id, strengthDir)
		}
		pick := func(cfg heuristic.Config) Result {
			return Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
		}
		if r := pick(heuristic.DefaultConfig()); !strings.HasSuffix(r.Label, "targeting Mother of Runes") {
			t.Errorf("%s on: the bot chose %q (%s), want Mother of Runes's protection on herself", id, r.Label, r.Reason)
		}
		if r := pick(off); r.Label != "Pass priority" {
			t.Errorf("%s off: the bot chose %q (%s), want the pass it made in the game", id, r.Label, r.Reason)
		}
	}
}
