package heuristic

import (
	"reflect"
	"slices"
	"strings"
	"unsafe"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// bf_order.go (#10238, eng13): the battlefield in a stable order.
//
// st.bf is a map, and Go iterates a map in a different order every time.
// A loop over it that sums floats (a board's swept value, a payoff's
// yield) rounds differently in each order, and a loop that keeps the
// first or the best of equals keeps a different one. Either way one
// binary made two decisions from one position: at seed 2920113 turn 10
// (curated 1, game 14) esper-control's Farewell was cast with or without
// "Exile all graveyards" on different runs, because wipeBoardShare's sum
// over st.bf moved the last bit of three mode sets' prices, and the
// two-mode and three-mode sets of the same sweep tie but for that bit.
// Ordering by instance ID would not do: the IDs are fresh UUIDs in every
// game, so a lockstep replay would still fork (bot.md, Lockstep runs).
//
// bfCards is the cards of st.bf in the order the view lists the
// battlefield. That order comes from the game, so a replay sees it again.
// Every state that rebuilds bf builds it from its view's battlefield, so
// the walk finds every entry; anything it did not find (none today) is
// appended by instance ID, so the result is at least the same in-process.

// bfOrderCache is bfCards' cache: the order and the map it was built from.
// It is a memory, so hand_keep_memo.go leaves it out of its key.
type bfOrderCache struct {
	of    unsafe.Pointer
	n     int
	cards []*protocol.CardView
}

// bfCards is st.bf's cards in battlefield order. The slice is shared:
// callers range over it and do not change it.
func (st *state) bfCards() []*protocol.CardView {
	of := reflect.ValueOf(st.bf).UnsafePointer()
	if c := st.bfOrder; c != nil && c.of == of && c.n == len(st.bf) && of != nil {
		return c.cards
	}
	out := make([]*protocol.CardView, 0, len(st.bf))
	if st.view != nil {
		// A key is taken once: two view cards with one ID (a test's
		// blank IDs) are one bf entry, as they were when ranged.
		taken := make(map[string]bool, len(st.bf))
		for i := range st.view.Battlefield.Cards {
			id := st.view.Battlefield.Cards[i].InstanceID
			if c, ok := st.bf[id]; ok && !taken[id] {
				taken[id] = true
				out = append(out, c)
			}
		}
		if len(out) != len(st.bf) {
			out = st.bfLeftovers(out)
		}
	} else {
		out = st.bfLeftovers(out)
	}
	// A new cache, never one written in place: a copied state shares the
	// pointer, and its own bf is checked against `of` on the next read.
	st.bfOrder = &bfOrderCache{of: of, n: len(st.bf), cards: out}
	return out
}

// bfLeftovers appends the entries of st.bf that out lacks, by key.
func (st *state) bfLeftovers(out []*protocol.CardView) []*protocol.CardView {
	have := make(map[*protocol.CardView]bool, len(out))
	for _, c := range out {
		have[c] = true
	}
	var keys []string
	// The one loop that ranges the map itself: sorted below.
	for k, c := range st.bf {
		if !have[c] {
			keys = append(keys, k)
		}
	}
	slices.SortFunc(keys, strings.Compare)
	for _, k := range keys {
		out = append(out, st.bf[k])
	}
	return out
}
