package heuristic

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// loadSuspendWindow is judged46's window judged-08c59e3d-157-s0 (#7483):
// mkc-revenant-recon on round 2 with Swamp and Island untapped, Arcane
// Signet castable and Watcher of Hours' suspend {1}{U} on offer.
func loadSuspendWindow(t *testing.T) aiseat.Input {
	t.Helper()
	f, err := os.Open("../suite/testdata/strength/judged-08c59e3d-157-s0.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var pos struct {
		Input aiseat.Input `json:"input"`
	}
	if err := json.NewDecoder(zr).Decode(&pos); err != nil {
		t.Fatal(err)
	}
	return pos.Input
}

func labelOf(in aiseat.Input, d aiseat.Decision) string {
	if d.Index < 0 || d.Index >= len(in.Moves) {
		return ""
	}
	return in.Moves[d.Index].Label
}

// TestSignetBeforeTheSuspendItCantBePaidBeside is #7483's board: two
// lands pay for the Signet or the suspend, not both. With the switch on
// the Signet goes first; off, the flat +1.00 suspend wins.
func TestSignetBeforeTheSuspendItCantBePaidBeside(t *testing.T) {
	in := loadSuspendWindow(t)
	d, err := NewWithConfig(DefaultConfig()).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := labelOf(in, d); got != "Cast Arcane Signet" {
		t.Errorf("switch on: chose %q (%s), want Cast Arcane Signet", got, d.Reason)
	}
	off := DefaultConfig()
	off.SpecialYieldsToRamp = false
	d, err = NewWithConfig(off).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := labelOf(in, d); !strings.HasPrefix(got, "Suspend") {
		t.Errorf("switch off: chose %q (%s), want the suspend", got, d.Reason)
	}
}

// TestSuspendKeepsItsPriceWhenBothFit: with two more untapped lands the
// mana pays for the Signet and the suspend, so the suspend is not
// marked down.
func TestSuspendKeepsItsPriceWhenBothFit(t *testing.T) {
	in := loadSuspendWindow(t)
	cards := in.View.Battlefield.Cards
	for _, c := range cards {
		if c.Controller == in.Seat.String() && (c.Name == "Swamp" || c.Name == "Island") && !c.Tapped {
			c.InstanceID += "-copy"
			in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, c)
		}
	}
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	if n := len(st.manaAvailable(p.manaModel(st))); n != 4 {
		t.Fatalf("%d mana open, want 4", n)
	}
	for i, m := range in.Moves {
		if m.Kind != legal.KindSpecialAction {
			continue
		}
		if _, _, ok := p.specialYield(st, in.Moves, i, p.cfg.SpecialActionValue, p.cfg.PassThreshold); ok {
			t.Errorf("%q yields with four lands open; want its flat price", m.Label)
		}
	}
}

// TestSuspendKeepsItsPriceWithNoRock: without the Signet on offer the
// suspend is the window's move, as before.
func TestSuspendKeepsItsPriceWithNoRock(t *testing.T) {
	in := loadSuspendWindow(t)
	var moves []legal.Move
	for _, m := range in.Moves {
		if m.Label != "Cast Arcane Signet" {
			moves = append(moves, m)
		}
	}
	in.Moves = moves
	d, err := NewWithConfig(DefaultConfig()).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := labelOf(in, d); !strings.HasPrefix(got, "Suspend") {
		t.Errorf("chose %q (%s), want the suspend", got, d.Reason)
	}
}
