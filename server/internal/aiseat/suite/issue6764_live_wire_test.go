package suite

import (
	"context"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestOldFreeValueWindowsPassOnTodaysWire asks #6764's windows again with
// what a live view now declares. They were captured before
// `decline_draws`, `graveyard_for_token`, Oblivion Sower's `battlefield`
// or Hazezon's Desert payoff reached the wire, so the frozen files stay
// known misses, and this test says the bot gets them right today. The
// declarations are set on a copy; the shared positions are not touched.
func TestOldFreeValueWindowsPassOnTodaysWire(t *testing.T) {
	draws := func(v *protocol.GameView) { v.PendingChoices[0].DeclineDraws = 1 }
	token := func(v *protocol.GameView) { v.PendingChoices[0].ChooseDestination = "graveyard_for_token" }
	put := func(v *protocol.GameView) { v.PendingChoices[0].ChooseDestination = "battlefield" }
	desert := func(v *protocol.GameView) {
		v.Battlefield.Cards = slices.Clone(v.Battlefield.Cards)
		for i := range v.Battlefield.Cards {
			if c := &v.Battlefield.Cards[i]; c.Name == "Hazezon, Shaper of Sand" {
				c.AbilityRows = append(slices.Clone(c.AbilityRows), protocol.AbilityRowView{
					Kind:    "triggered",
					Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Tokens: 2, LandSubtype: "Desert"}},
				})
			}
		}
	}
	windows := map[string]func(*protocol.GameView){
		"judged-7764df4a-1413-s1": draws,
		"judged-80f93bba-2252-s1": draws,
		"judged-59f74202-1680-s0": draws,
		"judged-e28b8f0f-1104-s1": draws,
		"judged-21a88887-1692-s1": draws,
		"judged-73611313-893-s3":  draws,
		"judged-5e9bbe7f-332-s3":  token,
		"judged-b928f709-1130-s1": token,
		"judged-7aeb0df0-1296-s2": put,
		"judged-a747fe19-2654-s1": desert,
	}
	var positions []Position
	for _, p := range loadStrength(t) {
		declare := windows[p.ID]
		if declare == nil {
			continue
		}
		p.Input.View.PendingChoices = slices.Clone(p.Input.View.PendingChoices)
		declare(&p.Input.View)
		positions = append(positions, p)
	}
	if len(positions) != len(windows) {
		t.Fatalf("found %d of the %d #6764 positions in %s", len(positions), len(windows), strengthDir)
	}
	for _, r := range Run(context.Background(), positions, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
	}
}

// TestBrainstormPutsTheOnlyLandOnTop pins #6764's judged35 window
// (Config.LandOnTopOfUncastable): with four lands out, Ugin, the Spirit
// Dragon goes under the only land in hand.
func TestBrainstormPutsTheOnlyLandOnTop(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-ea93e63b-810-s3" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #6764 positions in %s", len(positions), strengthDir)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.LandOnTopOfUncastable = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
}
