package heuristic

import (
	"context"
	"testing"
)

// edict_payoff_keep_internal_test.go is #9296 (bot262),
// Config.EdictKeepsDeathPayoff (edict_payoff_keep.go), on a logged window:
// seed 26296306, turn 9, Teysa Karlov's seat under an edict with Morbid
// Opportunist, Blood Artist, Mirkwood Bats, three Spawn tokens and
// Spawning Pit.
func TestAnEdictKeepsTheDeathPayoffBesideItsFodder9296(t *testing.T) {
	const (
		spawn       = "Sacrifice a creature or planeswalker: choose Spawn"
		opportunist = "Sacrifice a creature or planeswalker: choose Morbid Opportunist"
	)
	in := loadStrengthPosition(t, "judged-f30843b4-1816-s1")
	decide := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := decide(DefaultConfig()); got != spawn {
		t.Errorf("the edict took %q, want a Spawn token", got)
	}
	off := DefaultConfig()
	off.EdictKeepsDeathPayoff = false
	if got := decide(off); got != opportunist {
		t.Errorf("with EdictKeepsDeathPayoff off it chose %q; the test no longer shows the difference", got)
	}
}

// With one other creature, the edict's other pick is the only fodder, and
// its death now is credited already: nothing is charged.
func TestAnEdictChargesNothingForTheOtherPickAlone9296(t *testing.T) {
	in := loadStrengthPosition(t, "judged-f30843b4-1816-s1")
	p := New()
	st := p.newState(in)
	var opp string
	for id, c := range st.bf {
		if c.Controller == st.me && isCreature(c) && c.Name != "Morbid Opportunist" && c.Name != "Teysa Karlov" {
			delete(st.bf, id)
		}
		if c.Name == "Morbid Opportunist" && c.Controller == st.me {
			opp = id
		}
	}
	if opp == "" {
		t.Fatal("no Morbid Opportunist")
	}
	if got := p.edictPayoffKeep(st, []string{opp}); got != 0 {
		t.Errorf("charged %.2f with only Teysa staying, want 0", got)
	}
}
