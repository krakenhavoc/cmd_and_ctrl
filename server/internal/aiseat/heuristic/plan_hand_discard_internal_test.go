package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7634: a whole-hand discard goes after every other cast of the plan,
// whatever it is worth; a loot keeps its place, and so does a sweep that
// discards the hand too (Apocalypse).
func TestOrderHandDiscardsLast(t *testing.T) {
	for _, c := range []struct {
		name    string
		purpose *protocol.PurposeView
		sweep   bool
		on      bool
		last    bool
	}{
		{"windfall", &protocol.PurposeView{DiscardsHand: true}, false, true, true},
		{"switch off", &protocol.PurposeView{DiscardsHand: true}, false, false, false},
		{"a loot", &protocol.PurposeView{Draws: 2, Discards: 2}, false, true, false},
		{"apocalypse", &protocol.PurposeView{DiscardsHand: true}, true, true, false},
		{"no purpose", nil, false, true, false},
	} {
		wheel := &planCandidate{card: &protocol.CardView{Name: c.name, TypeLine: "Sorcery", Purpose: c.purpose},
			move: legal.Move{Kind: legal.KindCast}, value: 9, class: 2, baseClass: 2, sweep: c.sweep}
		boots := &planCandidate{card: &protocol.CardView{Name: "Lightning Greaves", TypeLine: "Artifact"},
			move: legal.Move{Kind: legal.KindCast}, value: 0.5, class: 2, baseClass: 2, index: 1}
		p := New()
		p.cfg.PlanHandDiscardsLast = c.on
		p.orderHandDiscardsLast([]*planCandidate{wheel, boots})
		for _, base := range []bool{false, true} {
			if got := planBefore(boots, wheel, base); got != c.last {
				t.Errorf("%s (base %v): the other cast goes first %v, want %v", c.name, base, got, c.last)
			}
		}
	}
}
