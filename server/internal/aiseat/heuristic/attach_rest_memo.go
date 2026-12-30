package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attach_rest_memo.go — perf8: the first-equip host table, worked out once
// a state for each Equipment row.
//
// firstEquipShortfall (attach_host.go) is asked once for every equip move
// on offer, and an Equipment has one equip move for each creature it can
// go on. Each ask priced every host (attachRestShortfall's net, and
// attachHostShortfall's gains), so a row with n hosts cost n² host prices,
// each an attack valuation (pumpAttackGain). On otc seed 2920901 turn 9
// that was 44% of the turn's decision time, and the slowest windows of the
// 100-game perf8 run were decisions of this shape.
//
// The table depends on the state, the Equipment, its row and the hosts,
// never on which host the move names, so it is kept by those and looked
// up for each move. The state is changed in place in places, so, as
// cleanup_price_memo.go does (#9914), the table answers only while every
// field it was made under is unchanged (cleanupPriceKey).

// attachRestTable is one Equipment row's host prices under one state.
type attachRestTable struct {
	in    cleanupPriceInputs
	src   *protocol.CardView
	row   *protocol.ActivatedAbilityView
	hosts []*protocol.CardView
	// net and gain are attachRestShortfall's net and attachHostGain for
	// each host, by index into hosts; rests is whether any host is a rest
	// point.
	net, gain []float64
	rests     bool
}

// attachRestTableFor is the table for src's row over hosts, from st's
// memory when it holds it.
func (p *Policy) attachRestTableFor(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, g attachGrant, hosts []*protocol.CardView) *attachRestTable {
	want := p.cleanupPriceKey(st)
	if st.attachRests != nil && st.attachRests.in != want {
		st.attachRests = nil
	}
	if m := st.attachRests; m != nil {
		for _, t := range m.tables {
			if t.src == src && t.row == row && slices.Equal(t.hosts, hosts) {
				return t
			}
		}
	}
	t := p.attachRestTableFresh(st, src, row, g, hosts, want)
	// The prices may have set something in place on their way: keep the
	// table only if the inputs stand.
	if p.cleanupPriceKey(st) == want {
		if st.attachRests == nil {
			st.attachRests = &attachRestMemo{in: want}
		}
		st.attachRests.tables = append(st.attachRests.tables, t)
	}
	return t
}

// attachRestMemo is one state's host tables.
type attachRestMemo struct {
	in     cleanupPriceInputs
	tables []*attachRestTable
}

// attachRestTableFresh prices every host, in hosts' order, under one push
// share, as attachRestShortfall's loop did.
func (p *Policy) attachRestTableFresh(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, g attachGrant, hosts []*protocol.CardView, in cleanupPriceInputs) *attachRestTable {
	t := &attachRestTable{in: in, src: src, row: row, hosts: slices.Clone(hosts),
		net: make([]float64, len(hosts)), gain: make([]float64, len(hosts))}
	done := st.sharePushes()
	defer done()
	for i, h := range hosts {
		v, gain, ok := p.attachRestNet(st, src, row, g, h, hosts)
		t.net[i], t.gain[i] = v, gain
		t.rests = t.rests || ok
	}
	return t
}

// at is the index of host in t's hosts, by pointer; -1 when it is not one.
func (t *attachRestTable) at(host *protocol.CardView) int {
	return slices.Index(t.hosts, host)
}

// attachRestShortfallOnce is attachRestShortfall from the table.
func (p *Policy) attachRestShortfallOnce(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, g attachGrant, target *protocol.CardView, hosts []*protocol.CardView) (float64, bool) {
	t := p.attachRestTableFor(st, src, row, g, hosts)
	if !t.rests {
		return 0, false
	}
	best := 0.0
	for i, v := range t.net {
		if i == 0 || v > best {
			best = v
		}
	}
	var mine float64
	if i := t.at(target); i >= 0 {
		mine = t.net[i]
	} else {
		done := st.sharePushes()
		mine, _, _ = p.attachRestNet(st, src, row, g, target, hosts)
		done()
	}
	return max(best-mine, 0), true
}

// attachHostShortfallOnce is attachHostShortfall from the table's gains.
func (p *Policy) attachHostShortfallOnce(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, g attachGrant, host *protocol.CardView, hosts []*protocol.CardView) float64 {
	t := p.attachRestTableFor(st, src, row, g, hosts)
	var mine float64
	if i := t.at(host); i >= 0 {
		mine = t.gain[i]
	} else {
		mine = p.attachHostGain(st, g, host)
	}
	best := mine
	for i, o := range t.hosts {
		if o.InstanceID == host.InstanceID {
			continue
		}
		best = max(best, t.gain[i])
	}
	return best - mine
}
