package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_rock_kicker_test.go — #8016: the idle-rock rule never cast
// Everflowing Chalice. data77's seed 7777107 (turn 9, postcombat main)
// passed with Labyrinth of Skophos and Talisman of Indulgence untapped and
// Chalice and Chalice (Multikicker {2}) on offer at −0.20: the unkicked
// cast makes no mana, and the kicked one's optional_costs read as a cost
// that is not mana.

// idleChalice is Everflowing Chalice in seat 0's hand; kicker overrides
// its multikicker offer when non-nil.
func idleChalice(kicker *protocol.OptionalCostView) protocol.CardView {
	oc := protocol.OptionalCostView{Index: 0, Key: "multikicker", Label: "Multikicker {2}", ManaCost: "{2}", MaxTimes: 20}
	if kicker != nil {
		oc = *kicker
	}
	return protocol.CardView{
		InstanceID: cardID(10), Name: "Everflowing Chalice",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{0}", KnownByYou: true,
		OptionalCosts: []protocol.OptionalCostView{oc},
		ManaAbilities: []protocol.ManaAbilityView{{Index: 0, TapCost: true, Label: "{T}: Add {C} for each charge counter on this artifact"}},
		Purpose:       &protocol.PurposeView{EntryCounters: &[]protocol.EntryCounterView{{Kind: "charge", AmountPerKick: 1}}},
	}
}

// idleChaliceBoard is the turn's last main phase with four untapped
// Forests, nothing else in hand, and Chalice offered at each kick count
// four mana pays.
func idleChaliceBoard(t *testing.T, kicker *protocol.OptionalCostView) aiseat.Input {
	t.Helper()
	var bf []protocol.CardView
	for i := 1; i <= 4; i++ {
		bf = append(bf, planForest(cardID(i)))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(idleChalice(kicker))), newSeat(1)},
		withTurn(9, 0, "postcombat_main"),
		withBattlefield(bf...),
	)
	plain := castMove(t, 0, cardID(10), "Cast Everflowing Chalice")
	plain.Cost = &legal.MoveCost{}
	once := castMove(t, 0, cardID(10), "Cast Everflowing Chalice (Multikicker {2})")
	once.Params = mustJSON(t, map[string]any{"instance_id": cardID(10), "from_zone": "hand", "optional_costs": []int{0}})
	once.Cost = &legal.MoveCost{Mana: "{2}"}
	twice := castMove(t, 0, cardID(10), "Cast Everflowing Chalice (Multikicker {2} ×2)")
	twice.Params = mustJSON(t, map[string]any{"instance_id": cardID(10), "from_zone": "hand", "optional_costs": []int{0, 0}})
	twice.Cost = &legal.MoveCost{Mana: "{4}"}
	return input(0, v, passMove(0), plain, once, twice)
}

func TestIdleChaliceIsCastWithItsKicks(t *testing.T) {
	in := idleChaliceBoard(t, nil)
	off := decideWith(t, in, func(c *heuristic.Config) { c.IdleRockPaysKicker = false })
	if in.Moves[off.Index].Kind != "pass" {
		t.Fatalf("with the switch off the bot makes %q (%s); this board no longer shows #8016", moveLabel(in, off), off.Reason)
	}
	if d := decideWith(t, in, nil); moveLabel(in, d) != "Cast Everflowing Chalice (Multikicker {2} ×2)" {
		t.Errorf("the bot makes %q (%s), want Chalice kicked twice: four idle mana buy a two-mana rock", moveLabel(in, d), d.Reason)
	}
}

// A kicker that costs more than mana keeps the normal bar.
func TestIdleChaliceKeepsANonManaKicker(t *testing.T) {
	for _, k := range []protocol.OptionalCostView{
		{Index: 0, Key: "multikicker", Label: "Multikicker—{2}, Pay 2 life", ManaCost: "{2}", MaxTimes: 20, PayLife: 2},
		{Index: 0, Key: "buyback", Label: "Buyback {2}", ManaCost: "{2}", MaxTimes: 1},
		{Index: 0, Key: "multikicker", Label: "Multikicker—{2}, Discard a card", ManaCost: "{2}", MaxTimes: 20, DiscardCards: 1},
	} {
		in := idleChaliceBoard(t, &k)
		if d := decideWith(t, in, nil); in.Moves[d.Index].Kind != "pass" {
			t.Errorf("%s: the bot makes %q (%s), want a pass: the kicker costs more than mana", k.Label, moveLabel(in, d), d.Reason)
		}
	}
}
