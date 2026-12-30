package heuristic

import (
	"math/rand/v2"
	"testing"
)

// #9948's last item: the cleanup discard's memory (cleanupPrices,
// cleanup_price_memo.go, #9914) is a memory, not an input, so setting it
// leaves the hand's keep prices where they are. Before it was named in
// handKeepMemoSkip, the first cleanup price of a state changed the keep
// memo's key and the whole hand was priced again.
func TestACleanupPriceLeavesTheHandKeepMemo9948(t *testing.T) {
	r := rand.New(rand.NewPCG(9948, 2))
	for board := range 20 {
		p, in := keepMemoBoard(t, r, 8+r.IntN(16))
		if !p.cfg.CleanupPriceOnce {
			t.Fatal("CleanupPriceOnce is off in the defaults; the test shows nothing")
		}
		st := p.newState(in)
		hand := st.seat.Hand.Cards
		for i := range hand {
			_ = st.handKeepValue(p.cfg, &hand[i])
		}
		memo := st.handKeeps.recent[0]
		_ = p.cleanupPriceOnce(st, hand[r.IntN(len(hand))].InstanceID)
		if st.cleanupPrices == nil {
			t.Fatalf("board %d: no cleanup price was remembered", board)
		}
		withMemoCheck(t, func() {
			for i := range hand {
				if got, want := st.handKeepValue(p.cfg, &hand[i]), st.handKeepValueNow(p.cfg, &hand[i]); got != want {
					t.Fatalf("board %d, %s: remembered %v, fresh %v", board, hand[i].Name, got, want)
				}
			}
		})
		if st.handKeeps.recent[0] != memo {
			t.Fatalf("board %d: a cleanup price made the hand be priced again", board)
		}
	}
}
