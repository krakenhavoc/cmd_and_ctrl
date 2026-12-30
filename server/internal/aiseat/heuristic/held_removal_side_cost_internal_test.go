package heuristic

import (
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// TestSideCostHoldReadsLifeAndDiscardOnly is #10312: Bitter Triumph's
// casts (3 life, or a discard) may be hold cards; a sacrifice, an exile,
// a Phyrexian symbol's life or energy keeps a cast out, as planEligible
// does.
func TestSideCostHoldReadsLifeAndDiscardOnly(t *testing.T) {
	params := func(kv map[string]any) json.RawMessage {
		kv["instance_id"] = "c1"
		kv["from_zone"] = "hand"
		b, _ := json.Marshal(kv)
		return b
	}
	cases := []struct {
		name string
		m    legal.Move
		want bool
	}{
		{"pay 3 life", legal.Move{Kind: legal.KindCast, Cost: &legal.MoveCost{Life: 3}, Params: params(map[string]any{"cost_branch": 1})}, true},
		{"discard a card", legal.Move{Kind: legal.KindCast, Params: params(map[string]any{"cost_branch": 0, "discard_ids": []string{"d1"}})}, true},
		{"sacrifice a creature", legal.Move{Kind: legal.KindCast, Params: params(map[string]any{"sacrifice_ids": []string{"s1"}})}, false},
		{"exile from hand", legal.Move{Kind: legal.KindCast, Params: params(map[string]any{"exile_from_hand_ids": []string{"e1"}})}, false},
		{"a Phyrexian symbol's life", legal.Move{Kind: legal.KindCast, Cost: &legal.MoveCost{Life: 2, PhyrexianLife: 2}, Params: params(map[string]any{"phyrexian_life": 1})}, false},
		{"energy", legal.Move{Kind: legal.KindCast, Cost: &legal.MoveCost{Energy: 2}, Params: params(map[string]any{})}, false},
		{"an activation", legal.Move{Kind: legal.KindActivate, Cost: &legal.MoveCost{Life: 2}, Params: params(map[string]any{})}, false},
	}
	for _, c := range cases {
		if got := sideCostOnly(c.m); got != c.want {
			t.Errorf("%s: sideCostOnly = %v, want %v", c.name, got, c.want)
		}
	}
	p := New()
	if !p.cfg.HoldRemovalSideCost {
		t.Fatal("HoldRemovalSideCost is off by default")
	}
}
