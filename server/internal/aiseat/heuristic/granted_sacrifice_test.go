package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// gourmandFood is Gourmand's Talent's granted Food row, "{2}, {T},
// Sacrifice this artifact: You gain 3 life.", on src.
func gourmandFood(src *protocol.CardView) {
	src.ActivatedAbilities = append(src.ActivatedAbilities, protocol.ActivatedAbilityView{
		Index: 0, TapCost: true, SacrificeSelf: true, ManaCost: "{2}",
		Label:     "{2}, {T}, Sacrifice this artifact: You gain 3 life.",
		GrantedBy: &protocol.GrantedByView{ID: cardID(9), Name: "Gourmand's Talent"},
		Purpose:   &protocol.PurposeView{Answers: &[]string{"value"}},
	})
}

// #7079, precon seed 50000 turn 12: Gourmand's Talent makes Sol Ring a
// Food, and the bot sacrificed it for 3 life at 41 life. The granted row
// has no priced purpose and no target, so it kept the flat ActivateBase
// with Sol Ring free; it now pays for Sol Ring and ranks below passing.
func TestGrantedFoodRowPaysForSolRing(t *testing.T) {
	ring := solRing(cardID(1), 0)
	gourmandFood(&ring)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(ring), withTurn(12, 0, "precombat_main"))
	m := activate(t, 0, ring.InstanceID, "Sol Ring: {2}, {T}, Sacrifice this artifact: You gain 3 life.", nil)
	in := input(0, v, passMove(0), m)

	pol := heuristic.New()
	if got := rankValue(t, pol, in, m.Label); got >= 0 {
		t.Errorf("Sol Ring's granted Food row priced %.3f, want below passing", got)
	}
	d, err := pol.Decide(context.Background(), in)
	if err != nil || in.Moves[d.Index].Kind != legal.KindPass {
		t.Fatalf("sacrificed Sol Ring for 3 life: %+v, %v", d, err)
	}

	cfg := heuristic.DefaultConfig()
	cfg.ChargeGrantedSacrifice = false
	off := heuristic.NewWithConfig(cfg)
	if got, want := rankValue(t, off, in, m.Label), cfg.ActivateBase; !nearly(got, want) {
		t.Errorf("switch off: priced %.3f, want the flat %.3f", got, want)
	}
}

// A token granted the same row is the fuel the flat proxy is for: a
// Treasure under Gourmand's Talent keeps ActivateBase.
func TestGrantedFoodRowOnATokenKeepsItsProxy(t *testing.T) {
	treasure := artifact(cardID(1), 0, "Treasure")
	treasure.IsToken = true
	treasure.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}"}}
	gourmandFood(&treasure)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(treasure), withTurn(12, 0, "precombat_main"))
	m := activate(t, 0, treasure.InstanceID, "Treasure: {2}, {T}, Sacrifice this artifact: You gain 3 life.", nil)
	in := input(0, v, passMove(0), m)
	if got, want := rankValue(t, heuristic.New(), in, m.Label), heuristic.DefaultConfig().ActivateBase; !nearly(got, want) {
		t.Errorf("Treasure's granted Food row priced %.3f, want the flat %.3f", got, want)
	}
}
