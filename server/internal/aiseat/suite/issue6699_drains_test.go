package suite

import (
	"context"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestDrainAndReturnPositions pins #6699's second pass: each position
// passes, and misses with its switch off.
func TestDrainAndReturnPositions(t *testing.T) {
	off := map[string]func(*heuristic.Config){
		// #8512's WipeReserveThinsOnBoards also casts the Damnation: it
		// takes a board worth more than the reserve waits for. Off too.
		"judged-b7662ab8-832-s1":  func(c *heuristic.Config) { c.OwnSweepDrains, c.WipeReserveThinsOnBoards = false, false }, // Damnation, not Gray Merchant
		"judged-b64d60fb-2001-s0": func(c *heuristic.Config) { c.HeldSweepFeedsDrains = false },                              // Cruel Celebrant, not Dusk Legion Sergeant
		"judged-3654fe08-2089-s0": func(c *heuristic.Config) { c.OutletFeedsPayoffs = false },                                // Carrion Feeder, not Plague Belcher
		"judged-33345d1b-1516-s2": func(c *heuristic.Config) { c.ShrinkTheFodder = false },                                   // the spent Merchant, not Plague Belcher
		"judged-366dcf34-2376-s0": func(c *heuristic.Config) { c.LeaveForRecursion = false },                                 // Deadly Dispute, not Carrion Feeder
		"judged-709dc879-1834-s0": func(c *heuristic.Config) { c.ReturnBounceLand = false },                                  // Golgari Rot Farm, not a Swamp
		"judged-d4572d75-2038-s3": func(c *heuristic.Config) { c.PriceCastTriggerPicks = false },                             // Lhurgoyf, not Bloodbraid Challenger
		"judged-a227a22f-655-s1":  func(c *heuristic.Config) { c.OpposingEntryCounters = false },                             // Grumgully, not Selfless Spirit
		"judged-e895f3fd-1399-s2": func(c *heuristic.Config) { c.ManaDenialByHand = false },                                  // a rock, not the flooded leader's land
	}
	ctx := context.Background()
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, p := range loadStrength(t) {
		disable, ok := off[p.ID]
		if !ok {
			continue
		}
		found++
		one := []Position{p}
		if r := Run(ctx, one, cur, RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
		cfg := heuristic.DefaultConfig()
		disable(&cfg)
		if r := Run(ctx, one, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with its switch off; the switch is not what fixes it", r.ID)
		}
	}
	if found != len(off) {
		t.Fatalf("found %d of the %d positions in %s", found, len(off), strengthDir)
	}
}

// Eternal Witness's return is declared since the position was frozen, and
// the frozen row does not say so. With it the bot takes a removal spell
// back, not Bane of Progress; a refresh of the position passes it.
func TestEternalWitnessTakesTheRemoval(t *testing.T) {
	ctx := context.Background()
	for _, p := range loadStrength(t) {
		if p.ID != "judged-e713e487-1319-s2" {
			continue
		}
		// The loaded positions are shared with the other tests.
		bf := slices.Clone(p.Input.View.Battlefield.Cards)
		p.Input.View.Battlefield.Cards = bf
		for i := range bf {
			if bf[i].Name == "Eternal Witness" {
				bf[i].AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: bf[i].AbilityRows[0].Label,
					Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{ToHand: true}}}}}
			}
		}
		cfg := heuristic.DefaultConfig()
		if r := Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("chose %q (%s)", r.Label, r.Reason)
		}
		cfg.ReturnRemovalToHand = false
		if r := Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Error("passes with ReturnRemovalToHand off; the switch is not what fixes it")
		}
		return
	}
	t.Fatal("judged-e713e487-1319-s2 is gone")
}
