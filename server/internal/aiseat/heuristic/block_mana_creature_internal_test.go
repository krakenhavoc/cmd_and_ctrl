package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// block_mana_creature_internal_test.go pins #7732's
// Config.BlockPricesManaCreatures on judged-051f7e10-2480-s1: at 40
// life, Salt Road Patrol (5/9) attacks, and Gyre Engineer (0/1, {T}:
// add {G}{U}) is the cheapest body to throw in front of it.

const gyreEngineerWindow = "judged-051f7e10-2480-s1"

func blockChose(t *testing.T, cfg Config, in aiseat.Input) string {
	t.Helper()
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label
}

func TestAManaCreatureIsNotChumpedAtFortyLife(t *testing.T) {
	in := loadStrengthPosition(t, gyreEngineerWindow)
	if got := blockChose(t, DefaultConfig(), in); got != "No blocks" {
		t.Errorf("chose %q, want No blocks: Gyre Engineer's mana is worth more than 5 life at 40", got)
	}
	off := DefaultConfig()
	off.BlockPricesManaCreatures = false
	if got := blockChose(t, off, in); got != "Block Salt Road Patrol with Gyre Engineer" {
		t.Errorf("switch off: chose %q; the test no longer shows the chump", got)
	}
}

// TestAManaCreatureStillChumpsWhenTheLifeIsNeeded: at 5 life the Patrol
// is lethal, and with every other blocker tapped Gyre Engineer is the
// only creature that can keep the bot alive. Its mana does not stop it.
func TestAManaCreatureStillChumpsWhenTheLifeIsNeeded(t *testing.T) {
	in := loadStrengthPosition(t, gyreEngineerWindow)
	for i := range in.View.Seats {
		if s := &in.View.Seats[i]; s.ID == in.Seat.String() {
			s.Life = 5
		}
	}
	var moves []int
	for i, m := range in.Moves {
		if m.Label == "Block Salt Road Patrol with Gyre Engineer" || m.Label == "No blocks" {
			moves = append(moves, i)
		}
	}
	if len(moves) != 2 {
		t.Fatalf("window moves changed: %d of the two expected", len(moves))
	}
	kept := in.Moves[:0:0]
	for _, i := range moves {
		kept = append(kept, in.Moves[i])
	}
	in.Moves = kept
	if got := blockChose(t, DefaultConfig(), in); got != "Block Salt Road Patrol with Gyre Engineer" {
		t.Errorf("at 5 life chose %q, want the chump that keeps the bot alive", got)
	}
}

// TestBlockerManaLossIsSpareBesideEnoughMana: the mana is priced in
// full only while the bot needs it; beside sources that cover its hand
// it costs SpareManaSourceCost, and a creature that makes no mana costs
// nothing more.
func TestBlockerManaLossIsSpareBesideEnoughMana(t *testing.T) {
	in := loadStrengthPosition(t, gyreEngineerWindow)
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	for _, c := range st.bf {
		switch c.Name {
		case "Gyre Engineer":
			// Sixteen other sources and an empty hand: spare.
			if got := p.blockerManaLoss(st, c); got != p.cfg.SpareManaSourceCost {
				t.Errorf("Gyre Engineer's mana costs %.2f, want the spare price %.2f", got, p.cfg.SpareManaSourceCost)
			}
		case "Jungle Lion":
			if got := p.blockerManaLoss(st, c); got != 0 {
				t.Errorf("Jungle Lion makes no mana but costs %.2f for it", got)
			}
		}
	}
}
