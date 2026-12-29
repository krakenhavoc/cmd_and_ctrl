package legal

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// bot281: what each modal step tells the seat's order about its bullet.
func TestModeStepFacts(t *testing.T) {
	opt := func(tp game.TargetPurpose) game.ModeOption {
		return game.ModeOption{Purpose: game.Purpose{Targets: game.ForTargets(tp)}}
	}
	ms := &game.ModeSpec{Options: []game.ModeOption{
		opt(game.TargetPurpose{Slot: 0, Damage: 2}),
		opt(game.TargetPurpose{Slot: 0, Draws: 2, Discards: 2}),
		opt(game.TargetPurpose{Slot: 0, Tokens: 1}),
		{},
		opt(game.TargetPurpose{Slot: 0, Draws: 2, LifeLoss: 2}),
		opt(game.TargetPurpose{Slot: 0, Discards: 2}),
		opt(game.TargetPurpose{Slot: 0, LifeGain: 3}),
		opt(game.TargetPurpose{Slot: 0, DamageIsX: true}),
	}}
	steps := func(opts ...int) []game.AnnouncedClause {
		out := make([]game.AnnouncedClause, len(opts))
		for i, o := range opts {
			out[i] = game.AnnouncedClause{Mode: i, Option: o}
		}
		return out
	}
	help, dmg2, none := modeStepFacts{helps: true}, modeStepFacts{damage: 2}, modeStepFacts{}
	for _, tc := range []struct {
		name string
		opts []int
		want []modeStepFacts
	}{
		{"damage and Treasure", []int{0, 2}, []modeStepFacts{dmg2, help}},
		{"loot and artifact", []int{1, 3}, []modeStepFacts{help, none}},
		{"draw and lose life", []int{4}, nil},
		{"discard", []int{5}, nil},
		{"life gain", []int{6}, []modeStepFacts{help}},
		{"X damage", []int{7, 3}, nil},
		{"damage and artifact", []int{0, 3}, []modeStepFacts{dmg2, none}},
	} {
		if got := modeStepFactsOf(ms, steps(tc.opts...)); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
	if modeStepFactsOf(nil, steps(0)) != nil {
		t.Error("a cast with no modes tells nothing")
	}
	if got := modeStepFactsOf(ms, []game.AnnouncedClause{{Option: -1}}); got != nil {
		t.Errorf("a non-modal step: got %v, want nil", got)
	}
}
