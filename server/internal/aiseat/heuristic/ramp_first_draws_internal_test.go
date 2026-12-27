package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

const harmonizeWindow = "testdata/bot249-harmonize-over-harrow.json.gz"

// TestRampFirstBeforeDraws is #9040's window (seed 24400004, simic-ramp,
// turn 3): Harrow or Simic Signet before Harmonize, and Harmonize with
// the switch off.
func TestRampFirstBeforeDraws(t *testing.T) {
	in := loadTestdataInput(t, harmonizeWindow)
	got := decideLabel(t, DefaultConfig(), in)
	if !strings.HasPrefix(got, "Cast Harrow") && got != "Cast Simic Signet" {
		t.Errorf("took %q, want Harrow or Simic Signet", got)
	}
	off := DefaultConfig()
	off.RampFirstBeforeDraws = false
	if got := decideLabel(t, off, in); got != "Cast Harmonize" {
		t.Errorf("with RampFirstBeforeDraws off: took %q, want Cast Harmonize", got)
	}
}

// TestRampFirstBeforeDrawsControls: the draw keeps its place on round 4,
// and when the ramp casts are priced at the bar or below.
func TestRampFirstBeforeDrawsControls(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	for _, tc := range []struct {
		name     string
		round    int
		rampVals float64
	}{
		{"round 4", 4, 1},
		{"ramp priced at zero", 3, 0},
	} {
		in := loadTestdataInput(t, harmonizeWindow)
		in.View.Turn.Number = tc.round
		st := p.newState(in)
		st.generalVals = make([]float64, len(in.Moves))
		harmonize := -1
		for i, m := range in.Moves {
			st.generalVals[i] = tc.rampVals
			if m.Label == "Cast Harmonize" {
				harmonize = i
			}
		}
		if harmonize < 0 {
			t.Fatal("no Harmonize on offer")
		}
		st.generalVals[harmonize] = 2.4
		if d, ok := p.rampFirst(st, in.Moves, aiseat.Decision{Index: harmonize}); ok {
			t.Errorf("%s: ramp first replaced Harmonize with %q", tc.name, in.Moves[d.Index].Label)
		}
	}
}

// TestRampFirstBeforeDrawsLeavesARampDrawAlone: a draw spell that also
// puts a land onto the battlefield, or one aimed at a permanent, is not
// a draw that yields.
func TestRampFirstBeforeDrawsLeavesARampDrawAlone(t *testing.T) {
	in := loadTestdataInput(t, harmonizeWindow)
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	for _, m := range in.Moves {
		if m.Label != "Cast Harmonize" {
			continue
		}
		cp := decode[castParams](m.Params)
		c := st.castSource(cp.InstanceID)
		if !p.rampFirstYieldsDraw(c, cp) {
			t.Fatal("Harmonize should yield to ramp")
		}
		lands := *c.Purpose
		lands.Lands = 1
		c.Purpose = &lands
		if p.rampFirstYieldsDraw(c, cp) {
			t.Error("a draw that also puts a land yields; want it left alone")
		}
		return
	}
	t.Fatal("no Harmonize on offer")
}
