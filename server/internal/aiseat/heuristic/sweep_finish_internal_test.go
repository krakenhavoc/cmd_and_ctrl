package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweepFinishInput is judged58's judged-9d341c25-977-s3 (#7832): Toxic
// Deluge (X = 7) on the stack under Valgavoth's own +1/+1-counter
// trigger, and a doomed Walking Ballista with one counter. Its frozen view
// carries the trigger's SourceCounters; without declared this takes the
// declaration away.
func sweepFinishInput(t *testing.T, declared bool) aiseat.Input {
	t.Helper()
	in := loadStrengthPosition(t, "judged-9d341c25-977-s3")
	if declared {
		return in
	}
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if !strings.HasPrefix(c.Name, "Valgavoth") {
			continue
		}
		for j := range c.AbilityRows {
			if strings.HasPrefix(c.AbilityRows[j].Label, "Put a +1/+1 counter") {
				c.AbilityRows[j].Purpose = nil
			}
		}
	}
	return in
}

func rankValue(t *testing.T, cfg Config, in aiseat.Input, suffix string) float64 {
	t.Helper()
	p := NewWithConfig(cfg)
	for _, c := range p.Rank(context.Background(), in) {
		if strings.HasSuffix(in.Moves[c.Index].Label, suffix) {
			return c.Value
		}
	}
	t.Fatalf("no move ends %q", suffix)
	return 0
}

// TestABallistaPingFinishesWhatASweepLeaves pins judged58's window: with
// the switch on, the last counter goes at Valgavoth, an 8/8 meeting the
// -7/-7 and left a 1/1; off, the ping is chip damage at a 7/7 and a
// player's face is worth more.
func TestABallistaPingFinishesWhatASweepLeaves(t *testing.T) {
	const valg, face = "targeting Valgavoth, Harrower of Souls", "targeting heuristic1"
	in := sweepFinishInput(t, true)
	on := DefaultConfig()
	if v, f := rankValue(t, on, in, valg), rankValue(t, on, in, face); v <= f {
		t.Errorf("switch on: Valgavoth %.2f, face %.2f: want the kill above the ping at a player", v, f)
	}
	off := DefaultConfig()
	off.SweepFinishesDamage = false
	if v, f := rankValue(t, off, in, valg), rankValue(t, off, in, face); v > f {
		t.Errorf("switch off: Valgavoth %.2f, face %.2f: the control case should still miss", v, f)
	}
}

// TestASweepAlreadyKillsWithoutTheGrowth is the same board without the
// trigger's declaration: Valgavoth, a 7/7, dies to -7/-7, so the ping at it
// is worth nothing.
func TestASweepAlreadyKillsWithoutTheGrowth(t *testing.T) {
	in := sweepFinishInput(t, false)
	if v := rankValue(t, DefaultConfig(), in, "targeting Valgavoth, Harrower of Souls"); v > 0 {
		t.Errorf("Valgavoth dies to the Deluge as it stands, but the ping at it is %.2f", v)
	}
}

// TestASweepFinishLeavesAnOpposingSurvivor is a 6/6 under a -5/-5
// sweep: one damage kills the 1/1 left over.
func TestASweepFinishLeavesAnOpposingSurvivor(t *testing.T) {
	st := &state{view: &protocol.GameView{}, stack: map[string]*protocol.CardView{}}
	deluge := &protocol.CardView{InstanceID: "s", Name: "Sweep", TypeLine: "Sorcery",
		Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "minus", Amount: 5}}}
	st.stack["s"] = deluge
	st.view.StackItems = []protocol.StackItemView{{ID: "s", Kind: "spell", SourceCardID: "s", Controller: "o"}}
	big := &protocol.CardView{InstanceID: "b", Name: "Big", TypeLine: "Creature — Beast", Power: 6, Toughness: 6, Controller: "o"}
	after, dmg, ok := st.stackSweepLeaves(big)
	if !ok || after == nil || after.Toughness != 1 || dmg != 0 {
		t.Fatalf("a 6/6 under -5/-5: got %+v, %d, %v; want a 1/1 left", after, dmg, ok)
	}
	small := &protocol.CardView{InstanceID: "c", Name: "Small", TypeLine: "Creature — Elf", Power: 2, Toughness: 2, Controller: "o"}
	if after, _, ok := st.stackSweepLeaves(small); !ok || after != nil {
		t.Errorf("a 2/2 under -5/-5 is already dead: got %+v, %v", after, ok)
	}
}
