package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_dry_run_wide_work_internal_test.go pins #10297: a dry run's meter
// (equip_dry_run_cap.go) also counts the wide swings its planner prices,
// each at its attackers times the defender's blockers, and only while a
// meter is hung on the state.

func TestDryRunMeterCountsWideSwings(t *testing.T) {
	in := raceInput()
	p := New()
	st := p.newState(in)
	var atk []*protocol.CardView
	blockers := 0
	def := st.opps[0]
	for _, c := range st.bfCards() {
		switch {
		case c.Controller == st.me && isCreature(c):
			atk = append(atk, c)
		case c.Controller == def.ID && isCreature(c):
			blockers++
		}
	}
	if len(atk) == 0 || blockers == 0 {
		t.Fatalf("window changed: %d attackers, %d blockers", len(atk), blockers)
	}
	// No meter: nothing counts, and the price is the same.
	v0, t0 := p.wideValueNow(st, def, nil, atk)
	m := st.crackMemo()
	if m == nil {
		t.Fatal("no crack memory on the state")
	}
	work := 0
	m.work = &work
	v1, t1 := p.wideValueNow(st, def, nil, atk)
	if v1 != v0 || t1 != t0 {
		t.Errorf("metered swing priced %.3f (%d through), want %.3f (%d) as unmetered", v1, t1, v0, t0)
	}
	// Asked again, the block tests are mostly the pair table's. On this
	// window the rest of the swing's work (its lethal matching and the
	// block tests asked afresh) counts 22 = 2(1+ab)+4 without the swing's
	// own count, and the swing's 1+ab lifts it to 31.
	work = 0
	p.wideValueNow(st, def, nil, atk)
	pairs := 1 + len(atk)*blockers
	if pairs != 9 {
		t.Fatalf("window changed: %d attackers, %d blockers", len(atk), blockers)
	}
	if want := 3*pairs + 4; work != want {
		t.Errorf("a swing of %d attackers into %d blockers asked again: work %d, want %d", len(atk), blockers, work, want)
	}
}
