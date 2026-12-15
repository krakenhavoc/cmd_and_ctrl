package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// The pump reaches only creatures at its power floor as it resolves
// (CR 611.2c), and copies: the view's cards keep their printed numbers.
func TestAttackPumpedReadsTheFloor(t *testing.T) {
	gore := &protocol.CardView{InstanceID: "g", Name: "Goreclaw", Power: 4, Toughness: 3,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
			Fires: "self_attacks", TeamPump: &protocol.PumpView{Power: 1, Toughness: 1, Keywords: []string{"trample"}}, TeamPumpMinPower: 4,
		}}}}
	hydra := &protocol.CardView{InstanceID: "h", Name: "Hydra", Power: 7, Toughness: 7, Abilities: []string{"infect"}}
	bear := &protocol.CardView{InstanceID: "b", Name: "Bear", Power: 3, Toughness: 3}
	out := attackPumped([]*protocol.CardView{gore, hydra, bear})
	want := map[string][2]int{"g": {5, 4}, "h": {8, 8}, "b": {3, 3}}
	for _, c := range out {
		w := want[c.InstanceID]
		if c.Power != w[0] || c.Toughness != w[1] {
			t.Errorf("%s is %d/%d, want %d/%d", c.Name, c.Power, c.Toughness, w[0], w[1])
		}
		if hasKeyword(c, "trample") != (c.InstanceID != "b") {
			t.Errorf("%s trample = %v", c.Name, hasKeyword(c, "trample"))
		}
	}
	if hydra.Power != 7 || hasKeyword(hydra, "trample") {
		t.Errorf("the view's Hydra was changed: %d power, %v", hydra.Power, hydra.Abilities)
	}
	// No pump row: the same slice back.
	if got := attackPumped([]*protocol.CardView{hydra, bear}); got[0] != hydra {
		t.Errorf("no pump row should leave the attackers as they are")
	}
}

// A chump blocker in front of a trampler soaks up its toughness, a
// deathtouch trampler loses one point per blocker, and a blocker that
// cannot block (a flier over a ground blocker) saves nothing.
func TestCrackThroughSoaksTrample(t *testing.T) {
	st := &state{me: "me"}
	weight := func(a *protocol.CardView) float64 { return float64(a.Power) }
	wurm := &protocol.CardView{InstanceID: "w", Power: 8, Toughness: 8, Abilities: []string{"trample"}}
	dt := &protocol.CardView{InstanceID: "d", Power: 8, Toughness: 8, Abilities: []string{"trample", "deathtouch"}}
	flier := &protocol.CardView{InstanceID: "f", Power: 3, Toughness: 3, Abilities: []string{"flying"}}
	bear := &protocol.CardView{InstanceID: "b", Power: 2, Toughness: 3}
	ox := &protocol.CardView{InstanceID: "o", Power: 0, Toughness: 4}
	cases := []struct {
		name      string
		attackers []*protocol.CardView
		blockers  []*protocol.CardView
		want      float64
	}{
		{"a chump on a trampler", []*protocol.CardView{wurm}, []*protocol.CardView{bear}, 5},
		{"two blockers on one trampler", []*protocol.CardView{wurm}, []*protocol.CardView{bear, ox}, 1},
		{"deathtouch trampler", []*protocol.CardView{dt}, []*protocol.CardView{bear, ox}, 6},
		{"the bear blocks the trampler, nothing stops the flier", []*protocol.CardView{wurm, flier}, []*protocol.CardView{bear}, 8},
		{"no blockers", []*protocol.CardView{wurm, flier}, nil, 11},
	}
	for _, c := range cases {
		if got := crackThrough(st, c.attackers, c.blockers, weight); got != c.want {
			t.Errorf("%s: %v through, want %v", c.name, got, c.want)
		}
	}
}
