package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestBoardReanimatorKeepsItsTarget pins #7625: with one experience counter
// Meren returns a card to hand, and Liliana, Death's Majesty can put the big
// creature onto the battlefield next turn, so the cheap one comes back. Each
// other case is one where Liliana has no use for it, or Meren's return is
// better.
func TestBoardReanimatorKeepsItsTarget(t *testing.T) {
	ghalta := creature(cardID(3), 0, "Ghalta", 12, 12)
	ghalta.ManaCost = "{5}{G}{G}{G}"
	soultrader := creature(cardID(4), 0, "Soultrader", 3, 3)
	soultrader.ManaCost = "{2}{B}"
	meren := protocol.TargetPurposeView{ReturnsWithinExperience: true}
	minus := -3
	// board is Meren's trigger over six lands, beside a planeswalker with
	// this loyalty whose −3 returns the legal cards. edit changes its row.
	board := func(experience, loyalty int, edit func(*protocol.ActivatedAbilityView), legal ...string) aiseat.Input {
		in := returnInput(t, meren, 0, 6, experience, ghalta, soultrader)
		pw := protocol.CardView{InstanceID: cardID(20), Name: "Liliana", TypeLine: "Legendary Planeswalker — Liliana",
			Owner: seatID(0).String(), Controller: seatID(0).String(), ManaCost: "{3}{B}{B}",
			KnownByYou: true, Counters: map[string]int{"loyalty": loyalty}}
		row := protocol.ActivatedAbilityView{Label: "−3", LoyaltyCost: &minus,
			LegalTargets: &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: legal},
			Purpose:      &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Reanimates: true}}}}
		if edit != nil {
			edit(&row)
		}
		pw.ActivatedAbilities = []protocol.ActivatedAbilityView{row}
		in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, pw)
		return in
	}
	both := []string{ghalta.InstanceID, soultrader.InstanceID}
	for _, tc := range []struct {
		name    string
		in      aiseat.Input
		on, off string
	}{
		{"Ghalta stays for Liliana's −3", board(1, 6, nil, both...), "Soultrader", "Ghalta"},
		{"not at two loyalty", board(1, 2, nil, both...), "Ghalta", "Ghalta"},
		{"not when the −3 can't target it", board(1, 6, nil, soultrader.InstanceID), "Ghalta", "Ghalta"},
		{"not when the row returns nothing", board(1, 6, func(r *protocol.ActivatedAbilityView) { r.Purpose = nil }, both...), "Ghalta", "Ghalta"},
		{"not for a creature that stays one turn", board(1, 6, func(r *protocol.ActivatedAbilityView) {
			r.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Reanimates: true, ReanimatesForTurn: true}}}
		}, both...), "Ghalta", "Ghalta"},
		{"with eight experience Meren puts it onto the battlefield herself", board(8, 6, nil, both...), "Ghalta", "Ghalta"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := chose(t, tc.in, decide(t, heuristic.NewWithConfig(heuristic.DefaultConfig()), tc.in)); got != tc.on {
				t.Errorf("on: chose %q, want %q", got, tc.on)
			}
			off := heuristic.DefaultConfig()
			off.KeepBoardReanimationTarget = false
			if got := chose(t, tc.in, decide(t, heuristic.NewWithConfig(off), tc.in)); got != tc.off {
				t.Errorf("off: chose %q, want %q", got, tc.off)
			}
		})
	}
}
