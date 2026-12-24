package heuristic

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestTreasuredOrder: the member that makes a Treasure goes as late as the
// set can still be paid, and never ahead of a sweep.
func TestTreasuredOrder(t *testing.T) {
	lands := func(n int) []manaUnit {
		out := make([]manaUnit, n)
		for i := range out {
			out[i] = manaB
		}
		return out
	}
	spell := func(cost string, treasures int, sweep bool) *planCandidate {
		return &planCandidate{cost: parseManaCost(cost, 0), treasures: treasures, sweep: sweep, class: 2, baseClass: 2}
	}
	for _, tc := range []struct {
		name  string
		lands int
		cands []*planCandidate
		want  []int // nil: not payable
	}{
		{"a pair", 4, []*planCandidate{spell("{3}", 0, false), spell("{2}", 1, false)}, []int{1, 0}},
		{"after what the lands pay for", 7, []*planCandidate{spell("{3}", 0, false), spell("{3}", 0, false), spell("{2}", 1, false)}, []int{0, 2, 1}},
		{"one maker pays for another", 3, []*planCandidate{spell("{2}", 1, false), spell("{2}", 1, false)}, []int{0, 1}},
		{"never ahead of a sweep", 5, []*planCandidate{spell("{4}", 0, true), spell("{2}", 1, false)}, nil},
		{"behind the sweep it does not pay for", 7, []*planCandidate{spell("{4}", 0, true), spell("{2}", 0, false), spell("{2}", 1, false)}, []int{0, 2, 1}},
		{"nothing makes one", 4, []*planCandidate{spell("{3}", 0, false), spell("{2}", 0, false)}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := setSearch{base: lands(tc.lands)}
			_, got, ok := s.treasured(tc.cands, identityOrder(len(tc.cands)), 1<<len(tc.cands)-1, nil)
			if ok != (tc.want != nil) || ok && !slices.Equal(got, tc.want) {
				t.Errorf("order %v, %v, want %v", got, ok, tc.want)
			}
		})
	}
}

// TestEnterTreasuresOfACast: a cast that may not enter with the row it
// shows makes no Treasure the plan counts.
func TestEnterTreasuresOfACast(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	card := protocol.CardView{TypeLine: "Creature — Goblin", AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Enters: true, EntersTreasures: 2}}}
	spell := card
	spell.TypeLine = "Sorcery"
	st := &state{}
	for _, tc := range []struct {
		name string
		card protocol.CardView
		cp   castParams
		want int
	}{
		{"cast for its mana cost", card, castParams{}, 2},
		{"for an alternative cost", card, castParams{AlternativeCost: "morph"}, 0},
		{"another face", card, castParams{Face: 1}, 0},
		{"not a permanent", spell, castParams{}, 0},
	} {
		if got := p.enterTreasures(st, &tc.card, tc.cp); got != tc.want {
			t.Errorf("%s: %d Treasures, want %d", tc.name, got, tc.want)
		}
	}
}
