package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// issue6765_tatyova_test.go pins #6765's Config.LandfallPayoffBeforeRamp
// (landfall_first.go) on `judged-af32aa6c-300-s1`: simic-ramp on round 3
// with six mana, Tatyova, Benthic Druid in the command zone and Three
// Visits, a Forest and Verdant Catacombs in hand. The turn plan cast Three
// Visits, then Tatyova, so Three Visits' Forest drew nothing. Tatyova
// first leaves one mana, the land drop adds one, and Three Visits still
// resolves this turn under Tatyova.

func tatyovaPosition(t *testing.T) Position {
	t.Helper()
	const id = "judged-af32aa6c-300-s1"
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range all {
		if p.ID == id {
			return p
		}
	}
	t.Fatalf("position %s not found in %s", id, strengthDir)
	return Position{}
}

func TestTatyovaBeforeThreeVisitsPosition(t *testing.T) {
	pos := tatyovaPosition(t)
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(heuristic.DefaultConfig()), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.LandfallPayoffBeforeRamp = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with LandfallPayoffBeforeRamp off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}

// Without the land drop the turn's six mana less Tatyova's five leave one,
// short of Three Visits' two, so Three Visits keeps its place.
func TestTatyovaWaitsWhenThreeVisitsWouldNotFit(t *testing.T) {
	pos := tatyovaPosition(t)
	in := pos.Input
	var moves []legal.Move
	for _, m := range in.Moves {
		if m.Kind != legal.KindLand {
			moves = append(moves, m)
		}
	}
	in.Moves = moves
	d, err := heuristic.NewWithConfig(heuristic.DefaultConfig()).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; got != "Cast Three Visits" {
		t.Errorf("chose %q (%s); want Three Visits, Tatyova first leaves one mana and no land drop", got, d.Reason)
	}
}
