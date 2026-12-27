package heuristic_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// convoke_taps_test.go — #7706: the creatures a convoke payment taps
// (tap_ids on a cast) are priced as blockers spent, as New Blood's tap
// is, and a non-creature artifact an improvise payment taps costs
// nothing.

func TestConvokeTapsArePricedAsBlockersSpent(t *testing.T) {
	stoke := spell(cardID(1), 0, "Stoke the Flames", "{2}{R}{R}")
	stoke.TypeLine = "Instant"
	stoke.TapCost = &protocol.TapCostView{Key: "convoke", ColorClause: true}
	bear := creature(cardID(10), 0, "Red Bear", 2, 2)
	bear2 := creature(cardID(11), 0, "Red Bear", 2, 2)
	trinket := protocol.CardView{InstanceID: cardID(12), Name: "Trinket", TypeLine: "Artifact",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	foe := creature(cardID(30), 1, "Ogre", 3, 3)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(stoke)), newSeat(1)},
		withBattlefield(append(manaLands(2, 0, 100), bear, bear2, trinket, foe)...), withTurn(8, 0, "precombat_main"))
	cast := func(label string, taps ...string) legal.Move {
		m := legal.Move{Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast, Label: label,
			Source: uuid.MustParse(stoke.InstanceID), Cost: &legal.MoveCost{Mana: "{R}{R}"},
			Params: mustJSON(t, map[string]any{"instance_id": stoke.InstanceID, "targets": []map[string]string{cardTarget(foe.InstanceID)}, "tap_ids": taps})}
		return m
	}
	moves := []legal.Move{cast("none"), cast("two bears", bear.InstanceID, bear2.InstanceID), cast("trinket", trinket.InstanceID)}
	in := input(0, v, append([]legal.Move{passMove(0)}, moves...)...)
	val := map[string]float64{}
	for _, c := range heuristic.New().Rank(context.Background(), in) {
		val[in.Moves[c.Index].Label] = c.Value
	}
	if !(val["two bears"] < val["none"]) {
		t.Fatalf("tapping two creatures priced %.2f, not below the same cast tapping none (%.2f)", val["two bears"], val["none"])
	}
	if val["trinket"] != val["none"] {
		t.Fatalf("tapping a plain artifact priced %.2f, want the untapped cast's %.2f", val["trinket"], val["none"])
	}
}
