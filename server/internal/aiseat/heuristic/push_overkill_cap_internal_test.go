package heuristic

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// loadOverkillWindow is judged38's window judged-bf497ad6-1621-s0: seat
// 0 has declared Grumgully, Bristly Bill and Hangarback Walker (no
// trample) at heuristic3 on 26, whose four untapped creatures block all
// three, and Mossborn Hydra, 1535/1535 trample menace, is still to
// declare. Only the Hydra makes the kill.
func loadOverkillWindow(t *testing.T) aiseat.Input {
	t.Helper()
	f, err := os.Open("../suite/testdata/strength/judged-bf497ad6-1621-s0.json.gz")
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

// TestThePushSendsTheTramplerThatMakesTheKill pins
// Config.PushOverkillCapped: the Hydra's 1509 points past the kill no
// longer price it below passing.
func TestThePushSendsTheTramplerThatMakesTheKill(t *testing.T) {
	in := loadOverkillWindow(t)
	d, err := NewWithConfig(DefaultConfig()).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; !strings.Contains(got, "with Mossborn Hydra") {
		t.Fatalf("picked %q (%s), want the Hydra's attack", got, d.Reason)
	}
	off := DefaultConfig()
	off.PushOverkillCapped = false
	d, err = NewWithConfig(off).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; got != "Pass priority" {
		t.Fatalf("switch off picked %q (%s), want the old pass", got, d.Reason)
	}
}

// TestOverkillChargeStillRanksTheSmallerKiller pins that the cap keeps
// #6773's order below it: less overkill is charged less, and the charge
// never reaches LethalBonus.
func TestOverkillChargeStillRanksTheSmallerKiller(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	if a, b := p.overkillCharge(2), p.overkillCharge(13); a >= b {
		t.Errorf("2 over charged %v, 13 over %v: want the smaller less", a, b)
	}
	if c := p.overkillCharge(1509); c >= p.cfg.LethalBonus {
		t.Errorf("1509 over charged %v, want below LethalBonus %v", c, p.cfg.LethalBonus)
	}
	off := DefaultConfig()
	off.PushOverkillCapped = false
	if c := NewWithConfig(off).overkillCharge(1509); c <= p.cfg.LethalBonus {
		t.Errorf("uncapped charge %v, want the old per-point charge past LethalBonus", c)
	}
}
