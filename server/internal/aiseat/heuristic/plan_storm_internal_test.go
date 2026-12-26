package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8330: a storm spell goes after the plan's other casts, whatever it is
// worth (seed 13800001 round 9: Elemental Eruption, then Winged Boots); a
// spell without storm keeps its place, and so does a storm sweep.
func TestOrderStormLast(t *testing.T) {
	for _, c := range []struct {
		name    string
		purpose *protocol.PurposeView
		sweep   bool
		on      bool
		last    bool
	}{
		{"elemental eruption", &protocol.PurposeView{Storm: 1, Tokens: 1, CreatureTokens: 1}, false, true, true},
		{"switch off", &protocol.PurposeView{Storm: 1, Tokens: 1, CreatureTokens: 1}, false, false, false},
		{"no storm", &protocol.PurposeView{Tokens: 1, CreatureTokens: 1}, false, true, false},
		{"a storm sweep", &protocol.PurposeView{Storm: 1}, true, true, false},
		{"no purpose", nil, false, true, false},
	} {
		storm := &planCandidate{card: &protocol.CardView{Name: c.name, TypeLine: "Sorcery", Purpose: c.purpose},
			move: legal.Move{Kind: legal.KindCast}, value: 5, class: 2, baseClass: 2, sweep: c.sweep}
		boots := &planCandidate{card: &protocol.CardView{Name: "Winged Boots", TypeLine: "Artifact — Equipment"},
			move: legal.Move{Kind: legal.KindCast}, value: 1.1, class: 2, baseClass: 2, index: 1}
		p := New()
		p.cfg.PlanStormLast = c.on
		p.orderStormLast([]*planCandidate{storm, boots})
		for _, base := range []bool{false, true} {
			if got := planBefore(boots, storm, base); got != c.last {
				t.Errorf("%s (base %v): the other cast goes first %v, want %v", c.name, base, got, c.last)
			}
		}
	}
}

// A draw with storm (Brain Freeze's kind) leaves the draws' class for the
// storm one too: the draws before it are copies as well.
func TestOrderStormLastMovesADraw(t *testing.T) {
	storm := &planCandidate{card: &protocol.CardView{Name: "Storm Draw", TypeLine: "Instant", Purpose: &protocol.PurposeView{Storm: 1, Draws: 1}},
		move: legal.Move{Kind: legal.KindCast}, value: 2, class: 1, baseClass: 1}
	p := New()
	p.orderStormLast([]*planCandidate{storm})
	if storm.class != planStormClass || storm.baseClass != planStormClass {
		t.Errorf("class %d/%d, want %d/%d", storm.class, storm.baseClass, planStormClass, planStormClass)
	}
}
