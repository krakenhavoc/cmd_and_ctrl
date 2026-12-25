package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// inspiring_call_draw_test.go is #7839: Inspiring Call draws a card for
// each creature its controller controls with a +1/+1 counter, and the bot
// cast it with none (bot63, seeds 796300300 turn 9 and 796300304 turn 6).
// The catalog now declares #6655's counted draw on it.

func inspiringCall(id string, declared bool) protocol.CardView {
	pv := &protocol.PurposeView{Answers: &[]string{"survive", "pump"}}
	if declared {
		pv.DrawsCounted = "creatures_with_plus_one_counter"
	}
	c := sorcery(id, 0, "Inspiring Call", "{2}{G}", pv)
	c.TypeLine = "Instant"
	return c
}

func countered(id, name string, n int) protocol.CardView {
	c := creature(id, 0, name, 2, 2)
	c.Counters = map[string]int{"+1/+1": n}
	return c
}

func TestInspiringCallWithNoCounteredCreatureIsNotCast(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	trostani := creature(cardID(10), 0, "Trostani, Selesnya's Voice", 2, 5)
	elves := creature(cardID(11), 0, "Llanowar Elves", 1, 1)
	if v := drawRank(t, cfg, inspiringCall(cardID(1), true), -1, 1, trostani, elves); v > cfg.PassThreshold {
		t.Errorf("Inspiring Call with no countered creature is priced %.2f, want at or below the pass threshold (%.2f)", v, cfg.PassThreshold)
	}
	// The row as it was declared kept the flat price and was cast. Since
	// #8205 that undeclared shape (survive|pump, no amount) is a shield
	// spell and kept too, so the comparison is made without that switch.
	old := cfg
	old.ShieldsTakeTeamTricks = false
	if v := drawRank(t, old, inspiringCall(cardID(1), false), -1, 1, trostani, elves); v <= cfg.PassThreshold {
		t.Errorf("undeclared Inspiring Call is priced %.2f; the test no longer shows the difference", v)
	}
}

func TestInspiringCallWithCounteredCreaturesDraws(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	a, b := countered(cardID(10), "Cordial Vampire", 3), countered(cardID(11), "Clavileño", 2)
	two := drawRank(t, cfg, inspiringCall(cardID(1), true), -1, 1, a, b)
	if two <= cfg.PassThreshold {
		t.Errorf("Inspiring Call over two countered creatures is priced %.2f, want it cast", two)
	}
	none := drawRank(t, cfg, inspiringCall(cardID(1), true), -1, 1)
	if two-none < 2*cfg.Weights.Hand-1e-9 {
		t.Errorf("two countered creatures add %.2f, want two cards (%.2f)", two-none, 2*cfg.Weights.Hand)
	}
}
