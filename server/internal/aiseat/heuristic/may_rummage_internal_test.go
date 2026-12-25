package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestMayRummageDrawsOnlyWithTheCardsToDiscard is #8026: Thrilling
// Discovery's "you may discard two cards. If you do, draw three cards"
// is credited its draws and charged its discards when the hand left
// after the cast holds two cards, and draws nothing with one.
func TestMayRummageDrawsOnlyWithTheCardsToDiscard(t *testing.T) {
	td := protocol.CardView{InstanceID: "td", Name: "Thrilling Discovery"}
	pv := &protocol.PurposeView{LifeGain: 2, Draws: 3, Discards: 2, DrawsIfDiscards: true}
	var ps purposeSet
	ps.add(pv)
	if ps.draws != 0 || ps.discards != 0 || ps.rummageDraws != 3 || ps.rummageDiscards != 2 {
		t.Fatalf("add folded the rummage in as %+v", ps)
	}
	if !ps.hasAmounts() {
		t.Fatal("a declared rummage is no amount")
	}
	hand := func(names ...string) *state {
		cards := []protocol.CardView{td}
		for i, n := range names {
			cards = append(cards, protocol.CardView{InstanceID: string(rune('a' + i)), Name: n})
		}
		return &state{seat: &protocol.PlayerView{Hand: protocol.ZoneView{Count: len(cards), Cards: cards}}}
	}
	cfg := DefaultConfig()
	if got := hand("Mountain", "Alchemist's Talent").withRummage(cfg, ps, &td); got.draws != 3 || got.discards != 2 {
		t.Errorf("two other cards: draws %d, discards %d, want 3 and 2", got.draws, got.discards)
	}
	if got := hand("Mountain").withRummage(cfg, ps, &td); got.draws != 0 || got.discards != 0 {
		t.Errorf("one other card: draws %d, discards %d, want 0 and 0", got.draws, got.discards)
	}
	// Cast from the graveyard (Pursue the Past's flashback), the whole
	// hand can be discarded.
	gy := protocol.CardView{InstanceID: "gy", Name: "Pursue the Past"}
	var one purposeSet
	one.add(&protocol.PurposeView{LifeGain: 2, Draws: 2, Discards: 1, DrawsIfDiscards: true})
	st := &state{seat: &protocol.PlayerView{Hand: protocol.ZoneView{Count: 1, Cards: []protocol.CardView{{InstanceID: "m", Name: "Mountain"}}}}}
	if got := st.withRummage(cfg, one, &gy); got.draws != 2 || got.discards != 1 {
		t.Errorf("flashback with one card in hand: draws %d, discards %d, want 2 and 1", got.draws, got.discards)
	}
	off := cfg
	off.PriceMayRummage = false
	if (&Policy{cfg: off}).purposePriced(ps) {
		t.Error("PriceMayRummage off still prices the declared rummage")
	}
}
