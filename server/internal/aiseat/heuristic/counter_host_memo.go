package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counter_host_memo.go — #9703: what a counter is worth on each creature a
// prompt offers, read once a prompt.
//
// counterHostPickValue prices an answer against the best creature on offer,
// so it priced every creature again for every answer. With 145 Ivy Lane
// Denizen triggers waiting and 187 creatures to choose from, one decision
// took 23 seconds.
//
// decideChoice prices every answer on one state that no answer changes, so
// the reads are kept while it does and dropped after. A copy of the state
// shares the pointer and may have another board, so the memory answers only
// the state it was made for. Outside decideChoice nothing is kept.

// counterHostMemo is the gains read for one state, by prompt.
type counterHostMemo struct {
	st      *state
	prompts map[*protocol.PendingChoiceView]*counterHostGains
}

// counterHostGains is the gain on each of the bot's creatures one prompt
// offers, and the best of them.
type counterHostGains struct {
	gain map[string]float64
	best float64
}

// keepCounterHosts keeps st's counter host gains until the returned func.
func (st *state) keepCounterHosts() func() {
	st.counterHosts = &counterHostMemo{st: st, prompts: map[*protocol.PendingChoiceView]*counterHostGains{}}
	return func() { st.counterHosts = nil }
}

// counterHostGains is what n +1/+1 counters add to each of the bot's
// creatures prompt ch offers, from st's memory when it holds them. Every
// caller asks with the same n.
func (p *Policy) counterHostGains(st *state, ch *protocol.PendingChoiceView, n int) *counterHostGains {
	m := st.counterHosts
	if m != nil && m.st != st {
		m = nil
	}
	if m != nil {
		if g := m.prompts[ch]; g != nil {
			return g
		}
	}
	g := &counterHostGains{gain: make(map[string]float64, len(ch.PickTarget.Cards))}
	for _, id := range ch.PickTarget.Cards {
		if c := st.bf[id]; c != nil && c.Controller == st.me {
			v := p.counterHostGain(st, c, n)
			g.gain[id] = v
			g.best = max(g.best, v)
		}
	}
	if m != nil {
		m.prompts[ch] = g
	}
	return g
}
