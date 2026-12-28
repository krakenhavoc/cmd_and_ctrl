package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// issue6765_declared_test.go replays the judged windows of #6765. Those
// that turn on Felidar Retreat's or Ob Nixilis, the Fallen's landfall row
// need the payoff their frozen views carry, as a live view does; the
// declarations are pinned by TestLandfallPayoffDeclarations.

// Ob Nixilis comes down before the Swamp because his row declares what a
// land pays; LandfallPayoffFirst alone does not decide this window.
func TestDeclaredObNixilisIsCastBeforeTheLand(t *testing.T) {
	pos, err := LoadFile(strengthDir + "/judged-1f80ae5e-2048-s0.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	outcome := func() Outcome {
		return Run(context.Background(), []Position{pos}, heuristic.New(), RunOptions{}).Results[0].Outcome
	}
	if got := outcome(); got != OutcomeAgree {
		t.Errorf("with the declared payoff: %v, want agree", got)
	}
	n := 0
	for s := range pos.Input.View.Seats {
		hand := pos.Input.View.Seats[s].Hand.Cards
		for i := range hand {
			if hand[i].Name != "Ob Nixilis, the Fallen" {
				continue
			}
			for r := range hand[i].AbilityRows {
				hand[i].AbilityRows[r].Purpose = nil
				n++
			}
		}
	}
	if n != 1 {
		t.Fatalf("cleared %d rows on Ob Nixilis, want 1", n)
	}
	if got := outcome(); got == OutcomeAgree {
		t.Error("still agrees without the declared payoff; the declaration is not what fixes it")
	}
}

// The judged windows each switch fixes, and the nearest ones it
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
		// #8436's two-turn tie-break also plays the Island that casts
		// Stonybrook Banneret now, so it goes off with this switch.
		// judged-085b122c-46-s2 was kept here until #9462 made it a known
		// miss (its shockland's prompt paid the life the label saves).
		{"LandDropUnlockFirst", func(c *heuristic.Config) { c.LandDropUnlockFirst, c.LandDropNextTurnCasts = false, false }, "judged-e4d27b79-262-s2", ""},
		{"LandDropSubtypePays", func(c *heuristic.Config) { c.LandDropSubtypePays = false }, "judged-e9cdc226-1088-s3", ""},
		{"IdleBounceLand", func(c *heuristic.Config) { c.IdleBounceLand = false }, "judged-7b511970-457-s3", ""},
		{"LandDropSpareAbility", func(c *heuristic.Config) { c.LandDropSpareAbility = false }, "judged-e42a20b2-1755-s3", "judged-91ede471-944-s0"},
		// #8476's margin also takes Temple of Enlightenment's window (it
		// spends two more over the two turns), so it goes off with this switch.
		{"LandTwoTurnsMore", func(c *heuristic.Config) { c.LandTwoTurnsMore, c.LandTwoTurnsSpendsMore = false, false }, "judged-8a4c6df8-560-s1", "judged-1408f749-183-s1"},
		{"DiscardLandBeforeDrop", func(c *heuristic.Config) { c.DiscardLandBeforeDrop = false }, "judged-364bb9b5-729-s3", ""},
		{"LandfallPayoffFirst", func(c *heuristic.Config) { c.LandfallPayoffFirst = false }, "judged-5ba7b0b8-1129-s1", ""},
		{"BattleLandEntry", func(c *heuristic.Config) { c.BattleLandEntry = false }, "judged-d5b862da-874-s0", ""},
		{"LandDropNextTurnCasts", func(c *heuristic.Config) { c.LandDropNextTurnCasts = false }, "judged-8c347a60-211-s1", "judged-e4d27b79-262-s2"},
		// #8476: two more mana value over two turns, with no commander in
		// either order; LandTwoTurnsMore's window keeps its answer.
		{"LandTwoTurnsSpendsMore", func(c *heuristic.Config) { c.LandTwoTurnsSpendsMore = false }, "judged-3f327f5a-423-s3", "judged-1408f749-183-s1"},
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
