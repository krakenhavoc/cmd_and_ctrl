package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #10163, data170's windows on develop fdafc6e3e: Laurine pays {2} and a Blood to
// goad herself (seed 17002015, turn 11), and {2} and Dream-Thief's Bandana
// to goad the bot's own Olivia (seed 17002016, turn 13), each at +0.30 over
// passing. Every legal goad is at the bot's own creature or one it has
// already goaded, so the goad stops nothing.
func TestLaurineDoesNotGoadTheBotsOwnCreature(t *testing.T) {
	for _, name := range []string{"data170-laurine-goads-herself", "data170-laurine-goads-olivia"} {
		in := loadWindow(t, name)
		if got := decidedLabel(t, DefaultConfig(), in); got != "Pass priority" {
			t.Errorf("%s: chose %q, want Pass priority", name, got)
		}
	}
}

func TestGoadRowUndeclared(t *testing.T) {
	sac := []string{"sac_outlet"}
	remove := []string{"sac_outlet", "remove"}
	for _, tc := range []struct {
		name string
		p    *protocol.PurposeView
		want bool
	}{
		{"none", nil, true},
		{"sac_outlet only", &protocol.PurposeView{Answers: &sac}, true},
		{"another answer", &protocol.PurposeView{Answers: &remove}, false},
		{"no answers", &protocol.PurposeView{}, false},
		{"sac_outlet and an effect", &protocol.PurposeView{Answers: &sac, LandEntry: "tapped"}, false},
	} {
		if got := goadRowUndeclared(tc.p); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}
