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

// TestSweepWaitsForItsDoomedAttackers is #8117's window, seed 9900207
// round 8 (judged-48b22780-1594-s2): Fumigate destroys all six creatures
// this seat can attack with, and seat 0 has no untapped creature that
// can block the Vampire Demon or the Bird. Fumigate waits for the second
// main phase, the land drop goes first, and the six are remembered for
// the turn.
func TestSweepWaitsForItsDoomedAttackers(t *testing.T) {
	in := loadStrengthInput(t, "judged-48b22780-1594-s2")
	p := NewWithConfig(DefaultConfig())
	d, err := p.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; got != "Play Swamp" || !strings.Contains(d.Reason, "waits for the second main phase") {
		t.Errorf("chose %q (%s), want the land drop with Fumigate put off", got, d.Reason)
	}
	st := p.newState(in)
	var names []string
	if p.swing != nil {
		for id := range p.swing.doomed {
			names = append(names, st.bf[id].Name)
		}
	}
	if len(names) != 6 {
		t.Errorf("remembered %v, want the six attackers", names)
	}
	off := DefaultConfig()
	off.SwingBeforeSweep = false
	d, err = NewWithConfig(off).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; got != "Cast Fumigate" {
		t.Errorf("SwingBeforeSweep off chose %q; the window no longer shows the difference (want Fumigate)", got)
	}
}

// TestSweepLeavesASurvivorItsBlockersCleared pins the rule's first
// condition on the same window with Clavileño made indestructible (as
// Anya, Merciless Angel was under Austere Command in 9900100 round 6): a
// creature that lives through the sweep wants it first, so it is cast
// now.
func TestSweepLeavesASurvivorItsBlockersCleared(t *testing.T) {
	in := loadStrengthInput(t, "judged-48b22780-1594-s2")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	idx := -1
	for i, m := range in.Moves {
		if m.Label == "Cast Fumigate" {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("no Fumigate on offer")
	}
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me && c.Name == "Clavileño, First of the Blessed" {
			c.Abilities = append(c.Abilities, "Indestructible")
		}
	}
	if _, ok := p.swingBeforeSweep(st, in.Moves, aiseat.Decision{Index: idx}); ok || p.swing != nil {
		t.Errorf("put Fumigate off with an indestructible attacker that lives through it")
	}
}

// TestDoomedCreaturesSwingFirst is a declare-attackers window from a
// replay of seed 9900102 round 6 (seq 1121), after Austere Command was
// put off: with the seat's creatures remembered, one attacks before any
// other attack plan, and a memo from another turn sends nothing.
func TestDoomedCreaturesSwingFirst(t *testing.T) {
	f, err := os.Open("testdata/swing-before-sweep-4f89cd51-1121-s2.json.gz")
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
	in := pos.Input
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	doomed := map[string]bool{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) {
			doomed[c.InstanceID] = true
		}
	}
	p.swing = &sweepSwing{seat: st.me, turn: st.turn, doomed: doomed}
	d, err := p.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(in.Moves[d.Index].Label, "Attack ") || !strings.Contains(d.Reason, "my own sweep removes it") {
		t.Errorf("chose %q (%s), want a doomed attacker sent", in.Moves[d.Index].Label, d.Reason)
	}
	// A memo from another turn is stale.
	p = NewWithConfig(DefaultConfig())
	p.swing = &sweepSwing{seat: st.me, turn: st.turn - 1, doomed: doomed}
	d, err = p.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(d.Reason, "my own sweep removes it") {
		t.Errorf("a stale memo sent %q", in.Moves[d.Index].Label)
	}
}
