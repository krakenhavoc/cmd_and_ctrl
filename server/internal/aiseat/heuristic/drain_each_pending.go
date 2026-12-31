package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// drain_each_pending.go is Config.DrainTargetCountsEach (#10379).
//
// data180's pendingDrainsAt counts the bot's own targeted drains already
// aimed at a seat, so a batch of Blood Artist triggers moves on once the
// seat is dead. It did not count the each-opponent drains in the same
// batch. Seed 19410801, round 5: a Wrath of God killed nineteen
// creatures under the bot's Blood Artist and Syr Konrad. Eighteen
// Konrad pings ("1 damage to each opponent") were in the batch, and
// eighteen of nineteen Blood Artist drains still picked the seat on 18,
// "closest to dead". The pings killed it, all eighteen of those drains
// were countered on resolution (CR 608.2b), and the seat on 24 lived
// on 5.
//
// An each-opponent drain reaches every opponent whatever order the
// batch is put in, so it is life that seat loses before or beside the
// targeted drain: the target drain past it is wasted either way.

// pendingEachDrains is the life the bot's own untargeted each-opponent
// drain items take from every opponent: each triggered item on the
// stack or in the pending trigger batch with no player target, whose
// source declares an each-opponent death drain, at that row's amount.
func (st *state) pendingEachDrains(cfg Config) int {
	if !cfg.DrainTargetCountsEach {
		return 0
	}
	n := 0
	items := st.view.StackItems
	pending := st.view.PendingTriggers
	for i := range len(items) + len(pending) {
		var it *protocol.StackItemView
		if i < len(items) {
			it = &items[i]
		} else {
			it = &pending[i-len(items)]
		}
		if it.Controller != st.me || it.Kind != "triggered" ||
			slices.ContainsFunc(it.Targets, func(r protocol.TargetRefView) bool { return r.Kind == "player" }) {
			continue
		}
		src := st.bf[it.SourceCardID]
		if src == nil {
			src = st.departedSource(cfg, it.SourceCardID)
		}
		amt := 0
		for _, r := range deathDrainRows(src) {
			if r.target == 0 {
				amt = max(amt, r.each)
			}
		}
		n += amt
	}
	return n
}
