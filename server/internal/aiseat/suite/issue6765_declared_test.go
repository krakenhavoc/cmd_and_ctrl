package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// issue6765_declared_test.go replays two frozen windows as a live view
// gives them now. Felidar Retreat's and Ob Nixilis, the Fallen's landfall
// rows declared no payoff when the positions were captured, so
// LandfallPayoffFirst could not see them; the declarations themselves are
// pinned by TestLandfallPayoffDeclarations.

// withDeclaredPayoff is position id's input with card name's landfall row
// in the bot's hand declaring pays, and that card's cast move.
func withDeclaredPayoff(t *testing.T, id, name string, pays protocol.LandfallPayoffView) aiseat.Input {
	t.Helper()
	pos, err := LoadFile(strengthDir + "/" + id + ".json.gz")
	if err != nil {
		t.Fatal(err)
	}
	in := pos.Input
	n := 0
	for s := range in.View.Seats {
		hand := in.View.Seats[s].Hand.Cards
		for i := range hand {
			if hand[i].Name != name {
				continue
			}
			for r := range hand[i].AbilityRows {
				if row := &hand[i].AbilityRows[r]; row.Kind == "triggered" {
					row.Purpose = &protocol.PurposeView{LandfallPayoff: &pays}
					n++
				}
			}
		}
	}
	if n != 1 {
		t.Fatalf("%s: declared %d rows on %s, want 1", id, n, name)
	}
	return in
}

func decideLabel(t *testing.T, cfg heuristic.Config, in aiseat.Input) (string, legal.Move) {
	t.Helper()
	d, err := heuristic.NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label, in.Moves[d.Index]
}

func TestDeclaredRetreatIsCastBeforeTheLand(t *testing.T) {
	in := withDeclaredPayoff(t, "judged-5ba7b0b8-1129-s1", "Felidar Retreat", protocol.LandfallPayoffView{Tokens: 1})
	if got, _ := decideLabel(t, heuristic.DefaultConfig(), in); got != "Cast Felidar Retreat" {
		t.Errorf("chose %q; want Felidar Retreat before the Forest", got)
	}
}

func TestDeclaredObNixilisIsCastBeforeTheLand(t *testing.T) {
	in := withDeclaredPayoff(t, "judged-1f80ae5e-2048-s0", "Ob Nixilis, the Fallen", protocol.LandfallPayoffView{Counters: 3})
	if got, _ := decideLabel(t, heuristic.DefaultConfig(), in); !strings.HasPrefix(got, "Cast Ob Nixilis") {
		t.Errorf("chose %q; want Ob Nixilis before the Swamp", got)
	}
}

// The judged windows each which-land switch fixes, and the nearest ones it
// must leave alone.
func TestLandChoiceSwitchesFixTheirWindows(t *testing.T) {
	ctx := context.Background()
	byID := map[string]Position{}
	for _, p := range loadStrength(t) {
		byID[p.ID] = p
	}
	agrees := func(cfg heuristic.Config, id string) bool {
		t.Helper()
		p, ok := byID[id]
		if !ok {
			t.Fatalf("position %s not found", id)
		}
		r := Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
		return r.Outcome == OutcomeAgree
	}
	for _, c := range []struct {
		name  string
		off   func(*heuristic.Config)
		fixes string
		keeps string
	}{
		{"LandDropXSinks", func(c *heuristic.Config) { c.LandDropXSinks = false }, "judged-a4ef6f71-1585-s0", ""},
		{"LandDropUnlockFirst", func(c *heuristic.Config) { c.LandDropUnlockFirst = false }, "judged-e4d27b79-262-s2", "judged-085b122c-46-s2"},
		{"LandDropSubtypePays", func(c *heuristic.Config) { c.LandDropSubtypePays = false }, "judged-e9cdc226-1088-s3", ""},
		{"IdleBounceLand", func(c *heuristic.Config) { c.IdleBounceLand = false }, "judged-7b511970-457-s3", ""},
		{"LandDropSpareAbility", func(c *heuristic.Config) { c.LandDropSpareAbility = false }, "judged-e42a20b2-1755-s3", "judged-91ede471-944-s0"},
		{"LandTwoTurnsMore", func(c *heuristic.Config) { c.LandTwoTurnsMore = false }, "judged-8a4c6df8-560-s1", "judged-1408f749-183-s1"},
		{"DiscardLandBeforeDrop", func(c *heuristic.Config) { c.DiscardLandBeforeDrop = false }, "judged-364bb9b5-729-s3", ""},
	} {
		if !agrees(heuristic.DefaultConfig(), c.fixes) {
			t.Errorf("%s: %s misses with the switch on", c.name, c.fixes)
		}
		cfg := heuristic.DefaultConfig()
		c.off(&cfg)
		if agrees(cfg, c.fixes) {
			t.Errorf("%s: %s still agrees with the switch off; it is not what fixes it", c.name, c.fixes)
		}
		if c.keeps != "" && !agrees(heuristic.DefaultConfig(), c.keeps) {
			t.Errorf("%s: %s is lost", c.name, c.keeps)
		}
	}
}
