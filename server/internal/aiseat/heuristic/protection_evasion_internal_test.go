package heuristic

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// TestProtectionNamesTheColourThatOpensTheKill pins the colour half of
// #6723's Mother of Runes window: when her grant resolves, green, the
// colour of every blocker at the seat Adeline kills, is the colour that
// makes the attack lethal; white, which nothing there is, is not.
func TestProtectionNamesTheColourThatOpensTheKill(t *testing.T) {
	f, err := os.Open("../suite/testdata/strength/judged-8807cd3a-1321-s2.json.gz")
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
	p := NewWithConfig(DefaultConfig())
	st := p.newState(pos.Input)
	if v := p.protectionKillColor(st, "G"); v <= 0 {
		t.Errorf("green: %v, want the kill's price", v)
	}
	if v := p.protectionKillColor(st, "W"); v != 0 {
		t.Errorf("white: %v, want nothing", v)
	}
	off := DefaultConfig()
	off.ProtectionEvasion = false
	q := NewWithConfig(off)
	if v := q.protectionKillColor(q.newState(pos.Input), "G"); v != 0 {
		t.Errorf("switch off, green: %v, want nothing", v)
	}
}
