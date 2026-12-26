package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestSaveRowSavesCombatDeaths (#8491, bot176): after blocks the bot
// passed with Selfless Spirit untapped while combat damage killed its
// creatures, Adeline and eleven blockers among them, because a `survive`
// save row waited for a stack item. With Config.SaveRowsSaveCombatDeaths
// it sacrifices the Spirit in the four windows where that keeps something,
// and still passes where only the Spirit itself dies; with the switch off
// it passes in all five, as it did in the games.
func TestSaveRowSavesCombatDeaths(t *testing.T) {
	const spirit = "Selfless Spirit: Sacrifice this creature: Creatures you control gain indestructible until end of turn."
	want := map[string]string{
		"judged-ea143e46-1721-s1": spirit,
		"judged-b22f9620-1681-s0": spirit,
		"judged-59a6310c-937-s1":  spirit,
		"judged-c7a142f6-1078-s2": spirit,
		"judged-2eb27c1b-1271-s3": "Pass priority",
	}
	byID := map[string]Position{}
	for _, p := range loadStrength(t) {
		byID[p.ID] = p
	}
	off := heuristic.DefaultConfig()
	off.SaveRowsSaveCombatDeaths = false
	for id, label := range want {
		pos, ok := byID[id]
		if !ok {
			t.Fatalf("%s is not in %s", id, strengthDir)
		}
		pick := func(cfg heuristic.Config) Result {
			return Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
		}
		if r := pick(heuristic.DefaultConfig()); r.Label != label {
			t.Errorf("%s on: the bot chose %q (%s), want %q", id, r.Label, r.Reason, label)
		}
		if r := pick(off); r.Label != "Pass priority" {
			t.Errorf("%s off: the bot chose %q (%s), want the pass it made in the game", id, r.Label, r.Reason)
		}
	}
}
