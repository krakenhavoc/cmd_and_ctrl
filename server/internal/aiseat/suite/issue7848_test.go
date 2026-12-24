package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// issue7848_test.go pins #7848 on `judged-a4ea04c8-1580-s2` (judged59,
// seed 7990401, lcc-explorers-of-the-deep, round 9): six untapped lands,
// Hakbal 12/12 and Tishana 13/13 able to attack into a seat at 12 with
// three blockers and no mana, and Thassa, God of the Sea's {1}{U}
// unblockable on offer at +50. Genesis Hydra for X=4 (+5.01) spends all
// six lands, and with SinkManaLast the sink waited behind it.
func TestThassasKillIsNotASinkTakenLast(t *testing.T) {
	const id = "judged-a4ea04c8-1580-s2"
	var pos Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			pos = p
		}
	}
	if pos.ID == "" {
		t.Fatalf("position %s not found in %s", id, strengthDir)
	}
	run := func(cfg heuristic.Config) Result {
		return Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
	}
	if r := run(heuristic.DefaultConfig()); r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %q (%s); want Thassa's unblockable on Hakbal or Tishana", r.Label, r.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.KillSinkFirst = false
	// The cast it takes instead moves with the rest of the heuristic
	// (Genesis Hydra when the window was recorded, Purestrain Genestealer's
	// plan on develop f4e4bc1b9); what matters is that it is a cast, not
	// the sink.
	if r := run(cfg); r.Outcome == OutcomeAgree || !strings.HasPrefix(r.Label, "Cast ") {
		t.Errorf("with KillSinkFirst off the bot chose %q (%s); want a cast ahead of the sink, so the switch is what fixes it", r.Label, r.Reason)
	}
}
