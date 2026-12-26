package heuristic

import (
	"context"
	"strings"
	"testing"
)

// TestAHoldUpIsKeptInTheSecondMainPhase pins #6770's data79 window: seed
// 7979304, round 7, blc-family-matters with 7 mana, Intellectual Offering
// and Arthur, Marigold Knight in hand. The precombat main phase holds 5
// mana for the Offering over Arthur; the same Policy, in the postcombat
// main phase of that turn, keeps the hold instead of casting Arthur with
// the Offering's mana. Off, the margin is charged again and Arthur is cast.
func TestAHoldUpIsKeptInTheSecondMainPhase(t *testing.T) {
	pre := loadTestdataInput(t, "testdata/bot163-hold-up-1215.json.gz")
	post := loadTestdataInput(t, "testdata/bot163-hold-up-1244.json.gz")
	run := func(cfg Config) (string, string) {
		p := NewWithConfig(cfg)
		d1, err := p.Decide(context.Background(), pre)
		if err != nil {
			t.Fatal(err)
		}
		d2, err := p.Decide(context.Background(), post)
		if err != nil {
			t.Fatal(err)
		}
		return d1.Reason, post.Moves[d2.Index].Label
	}
	why, label := run(DefaultConfig())
	if !strings.HasPrefix(why, "hold up: 5 mana for Intellectual Offering") {
		t.Fatalf("precombat: %q, want the hold-up for Intellectual Offering", why)
	}
	if strings.HasPrefix(label, "Cast Arthur") {
		t.Errorf("postcombat chose %q: want the precombat hold kept", label)
	}
	off := DefaultConfig()
	off.HoldUpKeepsTurn = false
	if _, label := run(off); !strings.HasPrefix(label, "Cast Arthur") {
		t.Errorf("switch off, postcombat chose %q: want Arthur, as before", label)
	}
	// A fresh Policy has no memo: the postcombat window alone casts Arthur.
	p := NewWithConfig(DefaultConfig())
	d, err := p.Decide(context.Background(), post)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(post.Moves[d.Index].Label, "Cast Arthur") {
		t.Errorf("no earlier hold, postcombat chose %q: want Arthur", post.Moves[d.Index].Label)
	}
}
