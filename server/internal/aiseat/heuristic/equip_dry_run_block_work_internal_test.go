package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_dry_run_block_work_internal_test.go pins #10287: a dry run's
// meter (equip_dry_run_cap.go) also counts the block tests and the lethal
// matchings its planner makes, which is where a wide token board's runs
// spend their time, and only while a meter is hung on the state.

func TestDryRunMeterCountsBlockTestsAndMatchings(t *testing.T) {
	in := raceInput()
	st := New().newState(in)
	var atk, blk []*protocol.CardView
	for _, c := range st.bfCards() {
		if c.Controller == st.me {
			atk = append(atk, c)
		} else {
			blk = append(blk, c)
		}
	}
	def := st.opps[0].ID
	// No meter: nothing counts, and nothing breaks.
	couldBlockNow(st, def, atk[0], blk[0])
	lethalCombat(st, def, atk, blk)
	m := st.crackMemo()
	if m == nil {
		t.Fatal("no crack memory on the state")
	}
	work := 0
	m.work = &work
	couldBlockNow(st, def, atk[0], blk[0])
	if work != 1 {
		t.Fatalf("one block test asked afresh: work %d, want 1", work)
	}
	work = 0
	lethalCombat(st, def, atk, blk)
	if min := 1 + len(atk)*len(blk); work < min {
		t.Errorf("one lethal matching of %d attackers and %d blockers: work %d, want at least %d", len(atk), len(blk), work, min)
	}
	// A nil state asks afresh and counts nowhere.
	couldBlockNow(nil, def, atk[0], blk[0])
}
