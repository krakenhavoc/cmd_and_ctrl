package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// removal_threat_test.go is #6719's Config.HoldOpensAttackMin: held
// instant removal is not released by a chip attack it opens.

func chipOpenings() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldOpensAttackMin = 0
	return heuristic.NewWithConfig(c)
}

// The B 5015 sw and C 5000 sw windows (judged-43378bff-798-s2,
// judged-475fdc7c-542-s1): removing the only blocker opened a swing of
// two damage into a seat on 30-odd, and the Rift went at it in the bot's
// own main phase.
func TestHeldRemovalIsNotSpentOnAChipAttack(t *testing.T) {
	pest := creature(cardID(5), 0, "Pest", 2, 1)
	in, label := holdTable(t, 0, "precombat_main", func(v *protocol.GameView) {
		v.Battlefield.Cards = append(v.Battlefield.Cards, pest)
		v.Seats[1].Life = 40
	})
	if got := chose(t, in, decide(t, chipOpenings(), in)); got != label {
		t.Fatalf("with the bar at PassThreshold the heuristic chose %q, want %q: the test shows nothing", got, label)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want a pass that keeps the removal for a two-damage swing into 40", got)
	}
}
