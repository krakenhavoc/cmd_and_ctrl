package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// last_outlet_internal_test.go is #8526 (bot192): the bot's only free
// sacrifice outlet keeps itself beside its death payoffs.

const seerSelf = "Viscera Seer: Sacrifice a creature: Scry 1. (sacrificing Viscera Seer)"

func moveIndex(t *testing.T, labels []string, label string) int {
	t.Helper()
	for i, l := range labels {
		if l == label {
			return i
		}
	}
	t.Fatalf("no move %q", label)
	return -1
}

// TestTheLastOutletDoesNotScryOffItself pins judged-7fb5b629-1372-s2:
// Viscera Seer, tapped under Kinjalli's Sunwing, beside Syr Konrad,
// Falkenrath Noble and Sanguine Bond in the bot's own main phase.
func TestTheLastOutletDoesNotScryOffItself(t *testing.T) {
	in := loadStrengthPosition(t, "judged-7fb5b629-1372-s2")
	labels := make([]string, len(in.Moves))
	for i, m := range in.Moves {
		labels[i] = m.Label
	}
	self := moveIndex(t, labels, seerSelf)
	decide := func(cfg Config) int {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return d.Index
	}
	if got := decide(DefaultConfig()); got == self {
		t.Errorf("the heuristic sacrificed Viscera Seer to itself")
	}
	off := DefaultConfig()
	off.KeepLastOutlet = false
	if got := decide(off); got != self {
		t.Errorf("with KeepLastOutlet off it chose %q; the test no longer shows the difference", labels[got])
	}

	p := New()
	st := p.newState(in)
	seer := st.bf[decode[activateParams](in.Moves[self].Params).SourceCardID]
	ids := []string{seer.InstanceID}
	// Konrad and Noble stay, beside five creatures: 0.60 × 2 × 3.
	if got, want := p.lastOutletKeep(st, seer, ids), p.cfg.DeathPayoff*2*outletFodderCap; got != want {
		t.Errorf("the last outlet keeps %.2f, want %.2f", got, want)
	}
	// Another creature's sacrifice is no outlet's.
	for id, c := range st.bf {
		if c.Name == "Bloodghast" {
			if got := p.lastOutletKeep(st, c, []string{id}); got != 0 {
				t.Errorf("Bloodghast keeps %.2f as an outlet, want 0", got)
			}
		}
	}
	// With a second outlet out, the Seer is no longer the last.
	for _, c := range st.bf {
		if c.Name == "Typhoid Rats" {
			c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "activated", SacrificeOutlet: true})
		}
	}
	if got := p.lastOutletKeep(st, seer, ids); got != 0 {
		t.Errorf("beside another outlet the Seer keeps %.2f, want 0", got)
	}
}
