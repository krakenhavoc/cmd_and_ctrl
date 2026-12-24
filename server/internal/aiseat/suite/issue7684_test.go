package suite

import (
	"context"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// issue7684_test.go pins #7684 on `judged-94fcbfcd-892-s2`
// (otc-desert-bloom, seed 240909, round 6): seven mana, Omnath, Locus of
// Rage, Cataclysmic Prospecting, a Mountain and a Forest in hand and
// Moraug, Fury of Akoum out. Omnath goes first and the land makes its 5/5.
// The frozen view predates the token's declared body, so it stays a known
// miss; the tests below use a copy that carries the declaration.

func omnathPosition(t *testing.T) Position {
	t.Helper()
	const id = "judged-94fcbfcd-892-s2"
	for _, p := range loadStrength(t) {
		if p.ID == id {
			return p
		}
	}
	t.Fatalf("position %s not found in %s", id, strengthDir)
	return Position{}
}

// withOmnathsToken is pos with the body a live view sends on Omnath's
// landfall row. The loaded position is shared, so the row is copied.
func withOmnathsToken(t *testing.T, pos Position) Position {
	t.Helper()
	n := 0
	out := stampHand(t, pos, "Omnath, Locus of Rage", func(c *protocol.CardView) {
		c.AbilityRows = slices.Clone(c.AbilityRows)
		for i := range c.AbilityRows {
			r := &c.AbilityRows[i]
			if r.Purpose == nil || r.Purpose.LandfallPayoff == nil {
				continue
			}
			ps, l := *r.Purpose, *r.Purpose.LandfallPayoff
			l.TokenPower, l.TokenToughness = 5, 5
			ps.LandfallPayoff = &l
			r.Purpose = &ps
			n++
		}
	})
	if n != 1 {
		t.Fatalf("declared the token on %d landfall rows; want Omnath's one", n)
	}
	return out
}

func TestOmnathBeforeTheLandForItsElemental(t *testing.T) {
	pos := withOmnathsToken(t, omnathPosition(t))
	run := func(cfg heuristic.Config) Result {
		return Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
	}
	if r := run(heuristic.DefaultConfig()); r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %q (%s); want Omnath", r.Label, r.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceLandfallTokenBodies = false
	if r := run(cfg); r.Outcome == OutcomeAgree {
		t.Error("with PriceLandfallTokenBodies off Omnath is still cast; the switch is not what fixes it")
	}
}

// The frozen view prices the wipe above Omnath. Its X of 5 spares Moraug,
// a 6/6; the Forest's mana would make it 6, so the land is not played
// before it.
func TestLandDoesNotGrowAWipeIntoItsOwnCreature(t *testing.T) {
	pos := omnathPosition(t)
	run := func(cfg heuristic.Config) Result {
		return Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
	}
	if r := run(heuristic.DefaultConfig()); r.Label == "Play Forest" || r.Label == "Play Mountain" {
		t.Errorf("today's heuristic chose %q (%s); X=6 kills its own Moraug", r.Label, r.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.LandBeforeXPricesX = false
	if r := run(cfg); r.Label != "Play Forest" {
		t.Errorf("with LandBeforeXPricesX off it chose %q (%s), want Play Forest; the switch is not what fixes it", r.Label, r.Reason)
	}
}
