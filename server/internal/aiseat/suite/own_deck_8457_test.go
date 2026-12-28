package suite

import (
	"context"
	"reflect"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// own_deck_8457_test.go is the suite's own-deck seam (#8457, ADR 0247): a
// position may carry its seat's decklist, and Run tells it to the policy
// for that position alone.
//
// The fixture is an esper-control window from a heads-up arena game
// against mono-black-aristocrats (turn 14, the bot at 11 life holding
// Diabolic Tutor and Treasure Cruise, Y'shtola in the command zone). It is
// not a strength position: its label is what Config.PriceTutorCasts
// prices once the bot knows its library, not a judged answer. Told the
// list, the tutor is cast; told nothing, the tutor is the flat +0.60 and
// the bot recasts Y'shtola.

const ownDeckFixture = "owndeck-diabolic-tutor-9d0e0301-723-s0"

func loadOwnDeckFixture(t *testing.T) Position {
	t.Helper()
	ps, err := Load("testdata/owndeck")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		if p.ID == ownDeckFixture {
			if len(p.OwnDeck) == 0 {
				t.Fatalf("%s carries no own_deck", p.ID)
			}
			return p
		}
	}
	t.Fatalf("no position %s in testdata/owndeck", ownDeckFixture)
	return Position{}
}

func heuristicTier(t *testing.T) aiseat.Policy {
	t.Helper()
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return cur
}

// TestAPositionsDecklistReachesThePolicy: the tier the strength suite
// seats (a wrapper round the heuristic) is told the position's list, and
// the answer depends on it.
func TestAPositionsDecklistReachesThePolicy(t *testing.T) {
	told := loadOwnDeckFixture(t)
	untold := told
	untold.ID += "-untold"
	untold.OwnDeck = nil
	ctx := context.Background()
	rep := Run(ctx, []Position{told, untold}, heuristicTier(t), RunOptions{Parallel: 4})
	if r := rep.Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("told its decklist, the bot chose %q (%s); want the tutor", r.Label, r.Reason)
	}
	if r := rep.Results[1]; r.Outcome == OutcomeAgree {
		t.Errorf("told no decklist, the bot still chose %q (%s): the list is not what moves it", r.Label, r.Reason)
	}

	cfg := heuristic.DefaultConfig()
	cfg.PriceTutorCasts = false
	if r := Run(ctx, []Position{told}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("with PriceTutorCasts off it still chose %q (%s): the switch is not what reads the list", r.Label, r.Reason)
	}
}

// TestRunForgetsAPositionsDecklist: after a position's own Run the policy
// knows no deck, so a later position without one is asked as before.
func TestRunForgetsAPositionsDecklist(t *testing.T) {
	told := loadOwnDeckFixture(t)
	untold := told
	untold.OwnDeck = nil
	cur := heuristicTier(t)
	ctx := context.Background()
	if r := Run(ctx, []Position{told}, cur, RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Fatalf("told its decklist, the bot chose %q (%s)", r.Label, r.Reason)
	}
	fresh := Run(ctx, []Position{untold}, heuristicTier(t), RunOptions{}).Results[0]
	after := Run(ctx, []Position{untold}, cur, RunOptions{}).Results[0]
	if after.Label != fresh.Label {
		t.Errorf("after a told position the same policy chose %q, a fresh one %q: the decklist outlived its position", after.Label, fresh.Label)
	}
}

// TestAPositionsDecklistSurvivesItsFile: Write keeps own_deck, so a
// position built or relabelled by hand doesn't lose its list.
func TestAPositionsDecklistSurvivesItsFile(t *testing.T) {
	p := loadOwnDeckFixture(t)
	path, err := p.Write(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	back, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p.OwnDeck, back.OwnDeck) {
		t.Errorf("own_deck did not survive Write: %d cards written, %d read back", len(p.OwnDeck), len(back.OwnDeck))
	}
}
