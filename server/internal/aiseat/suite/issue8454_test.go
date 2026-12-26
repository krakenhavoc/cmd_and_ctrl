package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestSaverKeepsAnIdleTap (#8454, judged90): on its own turn the bot
// tapped Mother of Runes for protection that shut out no blocker, in the
// main phase (seed 8990101 round 5, seq 849) and in the declare-attackers
// step at +0.20 "spare mana in combat" (8990101 seq 642, 8990100 seq
// 596). Still tapped on the next seat's turn, she could not save Aurelia
// from Blasphemous Act. With Config.SaverHoldsIdleTap the bot passes and
// keeps her untapped; with it off it takes her activation again.
func TestSaverKeepsAnIdleTap(t *testing.T) {
	ids := []string{"judged-eef68fab-849-s1", "judged-eef68fab-642-s1", "judged-b85c5f4b-596-s0"}
	byID := map[string]Position{}
	for _, p := range loadStrength(t) {
		byID[p.ID] = p
	}
	off := heuristic.DefaultConfig()
	off.SaverHoldsIdleTap = false
	for _, id := range ids {
		pos, ok := byID[id]
		if !ok {
			t.Fatalf("%s is not in %s", id, strengthDir)
		}
		pick := func(cfg heuristic.Config) Result {
			return Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
		}
		if r := pick(heuristic.DefaultConfig()); r.Label != "Pass priority" {
			t.Errorf("%s on: the bot chose %q (%s), want Pass priority", id, r.Label, r.Reason)
		}
		if r := pick(off); !strings.HasPrefix(r.Label, "Mother of Runes: {T}") {
			t.Errorf("%s off: the bot chose %q (%s), want Mother of Runes's activation it took in the game", id, r.Label, r.Reason)
		}
	}
}
