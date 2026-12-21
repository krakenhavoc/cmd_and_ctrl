package heuristic

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// loadStrengthInput reads a strength-suite position's input.
func loadStrengthInput(t *testing.T, id string) aiseat.Input {
	t.Helper()
	f, err := os.Open("../suite/testdata/strength/" + id + ".json.gz")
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

// TestPlanCastsWhatArmorcraftJudgeCountsFirst is #6655's
// judged-f542c2b6-444-s3: under Grumgully, the Generous, with Armorcraft
// Judge, Birds of Paradise and Elvish Mystic all castable, the dorks go
// first (each enters with a +1/+1 counter) so the Judge draws three, not
// one.
func TestPlanCastsWhatArmorcraftJudgeCountsFirst(t *testing.T) {
	in := loadStrengthInput(t, "judged-f542c2b6-444-s3")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := pick(DefaultConfig()); got != "Cast Birds of Paradise" && got != "Cast Elvish Mystic" {
		t.Errorf("chose %q, want a dork before the Judge", got)
	}
	off := DefaultConfig()
	off.PlanCountedDrawsLast = false
	if got := pick(off); got != "Cast Armorcraft Judge" {
		t.Errorf("switch off: chose %q, want the Judge first, as before", got)
	}
}

// TestArmorcraftJudgeCountsItsOwnCounter: the Judge's draw counts the
// creatures with a +1/+1 counter, and under Grumgully the Judge itself.
func TestArmorcraftJudgeCountsItsOwnCounter(t *testing.T) {
	in := loadStrengthInput(t, "judged-f542c2b6-444-s3")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	var judge, birds *protocol.CardView
	for _, c := range st.mine {
		switch c.Name {
		case "Armorcraft Judge":
			judge = c
		case "Birds of Paradise":
			birds = c
		}
	}
	if judge == nil || birds == nil {
		t.Fatal("the Judge or Birds is not in hand")
	}
	ps := castPurpose(judge, castParams{})
	if ps.drawsCounted != "creatures_with_plus_one_counter" {
		t.Fatalf("the Judge declares %q", ps.drawsCounted)
	}
	if n := st.drawnCards(ps, 0, false); n != 0 {
		t.Errorf("drawn on the board: %v, want 0 (no creature has a counter)", n)
	}
	if n := p.countedDrawSelf(st, ps, judge); n != 1 {
		t.Errorf("the Judge itself: %v, want 1 (Grumgully's counter)", n)
	}
	if !st.addsToCountedDraw(ps.drawsCounted, birds) {
		t.Error("Birds enters with Grumgully's counter, so it adds to the count")
	}
	// A creature already carrying a counter counts.
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Name == "Grumgully, the Generous" {
			c.Counters = map[string]int{"+1/+1": 1}
		}
	}
	if n := st.drawnCards(ps, 0, false); n != 1 {
		t.Errorf("drawn with a countered Grumgully: %v, want 1", n)
	}
	off := DefaultConfig()
	off.PlanCountedDrawsLast = false
	if n := NewWithConfig(off).countedDrawSelf(st, ps, judge); n != 0 {
		t.Errorf("switch off, the Judge itself: %v, want 0", n)
	}
}
