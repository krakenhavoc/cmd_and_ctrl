package heuristic

import (
	"context"
	"testing"
)

// own_holders_internal_test.go is #8317 (bot134): the bot's own Sower of
// Temptation is priced in combat with the card it holds
// (Config.PriceOwnHolders).
//
// Seed 13400205, turn 11, seat 0: its Sower held heuristic2's Edgar
// Markov, and Edgar was already attacking heuristic3's Ugin. The bot sent
// the Sower at Ugin too, "undefended" for 2 loyalty, past heuristic3's
// untapped Atraxa (4/4 flying, deathtouch), read as drawn by Edgar.
// Atraxa blocked the Sower, and Edgar went back to his owner.
func TestOwnHolderIsNotSentPastABlockerThatKillsIt(t *testing.T) {
	in := loadTestdataInput(t, "testdata/bot134-sower-at-ugin.json.gz")
	chose := func(on bool) string {
		cfg := DefaultConfig()
		cfg.PriceOwnHolders = on
		// #10004's free-kill guard at a walker stops this attack too
		// (Atraxa eats the Sower): off, so the test reads this switch.
		cfg.WalkerOutnumberLoss = false
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	const logged = "Attack Ugin, Eye of the Storms with Sower of Temptation"
	if got := chose(false); got != logged {
		t.Fatalf("switch off: chose %q, want the logged %q, or the test shows nothing", got, logged)
	}
	if got := chose(true); got == logged {
		t.Errorf("chose %q: the Sower still attacks past Atraxa", got)
	}
}

// The Sower's held card is counted only while it holds one: with Edgar
// Markov back on his owner's side the Sower is a 2/2 again.
func TestOwnHeldValueNeedsAHeldCard(t *testing.T) {
	in := loadTestdataInput(t, "testdata/bot134-sower-at-ugin.json.gz")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	var sower string
	for i := range in.View.Battlefield.Cards {
		if in.View.Battlefield.Cards[i].Name == "Sower of Temptation" {
			sower = in.View.Battlefield.Cards[i].InstanceID
		}
	}
	if v := st.ownHeldValue(p.cfg, st.bf[sower]); v <= 0 {
		t.Fatalf("Sower holding Edgar Markov: %.2f, want > 0", v)
	}
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Owner != in.Seat.String() {
			c.Controller = c.Owner
		}
	}
	p = NewWithConfig(DefaultConfig())
	st = p.newState(in)
	if v := st.ownHeldValue(p.cfg, st.bf[sower]); v != 0 {
		t.Errorf("Sower holding nothing: %.2f, want 0", v)
	}
	off := DefaultConfig()
	off.PriceOwnHolders = false
	if v := st.ownHeldValue(off, st.bf[sower]); v != 0 {
		t.Errorf("switch off: %.2f, want 0", v)
	}
}
