package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// TestSaverEvasionCountsAtAKill8610 is the other side of #8610: the same
// window as judged-d034b373-1715-s3, with the defender on 1 life, where
// the Human's evasion is a kill. There the grant is evasion that counts,
// so #8454's idle-tap gate leaves it alone. On 40 it is short of any
// kill and the gate holds it; with the switch off it never does.
func TestSaverEvasionCountsAtAKill8610(t *testing.T) {
	in := loadStrengthPosition(t, "judged-d034b373-1715-s3")
	mother := -1
	for i, m := range in.Moves {
		if m.Kind == legal.KindActivate && strings.HasPrefix(m.Label, "Mother of Runes") && strings.HasSuffix(m.Label, "targeting Human") {
			mother = i
			break
		}
	}
	if mother < 0 {
		t.Fatal("no Mother of Runes activation at a Human in the window")
	}
	idle := func(cfg Config, life int) bool {
		in := in
		in.View.Seats = append(in.View.Seats[:0:0], in.View.Seats...)
		for i := range in.View.Seats {
			if in.View.Seats[i].ID != in.Seat.String() && in.View.Seats[i].Life > 0 {
				in.View.Seats[i].Life = life
			}
		}
		p := NewWithConfig(cfg)
		return p.idleSaverTap(p.newState(in), in.Moves[mother])
	}
	if !idle(DefaultConfig(), 40) {
		t.Error("on 40 the grant adds 1 damage and kills no one; want it held as an idle tap")
	}
	if idle(DefaultConfig(), 1) {
		t.Error("on 1 the Human's evasion kills; want the grant to count as evasion")
	}
	off := DefaultConfig()
	off.SaverEvasionNeedsKill = false
	if idle(off, 40) {
		t.Error("with the switch off any evasion counts, as before #8610")
	}
}
