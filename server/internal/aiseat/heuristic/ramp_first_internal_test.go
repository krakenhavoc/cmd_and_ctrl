package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// decideLabel is the label of the move a Config's heuristic takes.
func decideLabel(t *testing.T, cfg Config, in aiseat.Input) string {
	t.Helper()
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label
}

func rampFirstOff() Config {
	c := DefaultConfig()
	c.RampFirstEarly = false
	return c
}

// TestRampFirstOnTurnsTwoAndThree pins the owner's decision of
// 2026-12-21 (#6655, #6625, ramp_first.go) on its two judged windows:
// Mind Stone before Arc Trail at an X=1 Goldvein Hydra on turn 2, and
// Arcane Signet or Nature's Lore before Goldvein Hydra for X=1 on turn
// 3. With the switch off the bot makes the old move.
func TestRampFirstOnTurnsTwoAndThree(t *testing.T) {
	cases := []struct {
		id, old string
		ramp    []string
	}{
		{"judged-a7a7de1a-261-s1", "Cast Arc Trail targeting Goldvein Hydra and heuristic3", []string{"Cast Mind Stone"}},
		{"judged-ad718dd3-369-s2", "Cast Goldvein Hydra for X=1", []string{"Cast Arcane Signet", "Cast Nature's Lore"}},
	}
	for _, c := range cases {
		in := loadStrengthPosition(t, c.id)
		got := decideLabel(t, DefaultConfig(), in)
		ok := false
		for _, r := range c.ramp {
			ok = ok || got == r
		}
		if !ok {
			t.Errorf("%s: took %q, want one of %q", c.id, got, c.ramp)
		}
		if got := decideLabel(t, rampFirstOff(), in); got != c.old {
			t.Errorf("%s with RampFirstEarly off: took %q, want %q", c.id, got, c.old)
		}
	}
}

// TestRampFirstStillAnswersAThreat: removal at an opponent's creature
// with 3 power or more, or at a commander, is not put behind the rock,
// and the rule covers turns 2 and 3 only.
func TestRampFirstStillAnswersAThreat(t *testing.T) {
	const id = "judged-a7a7de1a-261-s1"
	hydra := func(in aiseat.Input) int {
		for i := range in.View.Battlefield.Cards {
			if in.View.Battlefield.Cards[i].Name == "Goldvein Hydra" {
				return i
			}
		}
		t.Fatal("no Goldvein Hydra on the battlefield")
		return -1
	}
	p := NewWithConfig(DefaultConfig())
	arc := "Cast Arc Trail targeting Goldvein Hydra and heuristic3"
	for _, tc := range []struct {
		name   string
		mutate func(in *aiseat.Input)
	}{
		{"a 3-power Hydra", func(in *aiseat.Input) {
			h := &in.View.Battlefield.Cards[hydra(*in)]
			h.Power, h.Counters = 3, map[string]int{"+1/+1": 3}
		}},
		{"a commander Hydra", func(in *aiseat.Input) {
			in.View.Battlefield.Cards[hydra(*in)].IsCommander = true
		}},
		{"round 4", func(in *aiseat.Input) { in.View.Turn.Number = 4 }},
	} {
		in := loadStrengthPosition(t, id)
		tc.mutate(&in)
		st := p.newState(in)
		idx := -1
		for i := range in.Moves {
			if in.Moves[i].Label == arc {
				idx = i
			}
		}
		if idx < 0 {
			t.Fatalf("%s: no %q on offer", tc.name, arc)
		}
		st.generalVals = make([]float64, len(in.Moves))
		for i := range st.generalVals {
			st.generalVals[i] = 1
		}
		if d, ok := p.rampFirst(st, in.Moves, aiseat.Decision{Index: idx}); ok {
			t.Errorf("%s: ramp first replaced the removal with %q", tc.name, in.Moves[d.Index].Label)
		}
	}
}

// TestRampFirstReadsPowerWithoutAddingCounters: the view's power already
// includes the counters, so a creature shown at power 2 with a +1/+1
// counter is small, and one shown at 3 with a -1/-1 counter is not.
func TestRampFirstReadsPowerWithoutAddingCounters(t *testing.T) {
	for _, tc := range []struct {
		power    int
		counters map[string]int
		want     bool
	}{
		{2, map[string]int{"+1/+1": 1}, true},
		{2, map[string]int{"+1/+1": 2}, true},
		{3, map[string]int{"+1/+1": 1}, false},
		{3, map[string]int{"-1/-1": 1}, false},
	} {
		if got := smallCreature(&protocol.CardView{TypeLine: "Creature", Power: tc.power, Counters: tc.counters}); got != tc.want {
			t.Errorf("power %d with %v: small %v, want %v", tc.power, tc.counters, got, tc.want)
		}
	}
}

// TestRampFirstLeavesADorkAlone: a mana creature is ramp itself, and
// a rock is not put ahead of it.
func TestRampFirstLeavesADorkAlone(t *testing.T) {
	in := loadStrengthPosition(t, "judged-ad718dd3-369-s2")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	for i := range in.Moves {
		if in.Moves[i].Label != "Cast Goldvein Hydra for X=1" {
			continue
		}
		if !p.rampFirstYields(st, in.Moves[i]) {
			t.Fatal("the X=1 Hydra should yield to ramp")
		}
		c := st.castSource(decode[castParams](in.Moves[i].Params).InstanceID)
		c.ManaAbilities = append(c.ManaAbilities, protocol.ManaAbilityView{TapCost: true, Produced: "{G}"})
		if p.rampFirstYields(st, in.Moves[i]) {
			t.Error("a creature that makes mana yields to a rock; want it left alone")
		}
	}
}
