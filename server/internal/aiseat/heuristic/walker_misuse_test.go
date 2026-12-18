package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// walker_misuse_test.go: #6788's second slice. Lord Windgrace's +2
// ("Discard a card, then draw a card") discarded the castable Mossborn
// Hydra, the bot's only card (wide table E, seed 9025, turn 7), and
// Teferi, Master of Time on 3 loyalty spent itself on a −3 that phases
// a creature out for a turn (seed 9014, turn 6).

const (
	windgracePlus = "Lord Windgrace: +2: Discard a card, then draw a card. If a land card is discarded this way, draw an additional card."
	castHydra     = "Cast Mossborn Hydra"
	teferiLoot    = "Teferi, Master of Time: +1: Draw a card, then discard a card."
	teferiPhase   = "Teferi, Master of Time: −3: Target creature you don't control phases out."
)

// walkerRow is the activation of row i of walker w at loyalty cost n.
func walkerRow(t *testing.T, w protocol.CardView, i, n int, label string, targets ...map[string]string) legal.Move {
	params := map[string]any{"source_card_id": w.InstanceID, "ability_index": i}
	if len(targets) > 0 {
		params["targets"] = targets
	}
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: label, Source: uuid.MustParse(w.InstanceID),
		Params: mustJSON(t, params), Cost: &legal.MoveCost{Loyalty: n},
	}
}

// windgraceTable is seat 0 in its main phase with Windgrace on 5 loyalty,
// five untapped Forests and `hand`, offered the +2 and each cast in
// `casts`.
func windgraceTable(t *testing.T, hand []protocol.CardView, casts ...protocol.CardView) aiseat.Input {
	t.Helper()
	w := protocol.CardView{
		InstanceID: cardID(1), Name: "Lord Windgrace",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Windgrace", ManaCost: "{2}{B}{R}{G}",
		KnownByYou: true, Counters: map[string]int{"loyalty": 5}, StartingLoyalty: 5,
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: "+2: Discard a card, then draw a card. If a land card is discarded this way, draw an additional card.",
				SorcerySpeed: true, LoyaltyCost: loyaltyp(2), Purpose: &protocol.PurposeView{Draws: 1, Discards: 1}},
		},
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(append([]protocol.CardView{w}, forests(5, 10)...)...), withTurn(25, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	moves := []legal.Move{passMove(0), walkerRow(t, w, 0, 2, windgracePlus)}
	for _, c := range casts {
		moves = append(moves, castMove(t, 0, c.InstanceID, "Cast "+c.Name))
	}
	return input(0, v, moves...)
}

// hydra is a 2/1 whose cast is priced just below the loot, as the
// game's Hydra was (1.14 against the +2's 1.40).
func hydra() protocol.CardView {
	h := creature(cardID(2), 0, "Mossborn Hydra", 2, 1)
	h.TypeLine, h.ManaCost = "Creature — Elemental Hydra", "{2}{G}"
	return h
}

func TestLootWaitsForTheCastItWouldDiscard(t *testing.T) {
	h := hydra()
	in := windgraceTable(t, []protocol.CardView{h}, h)
	off := heuristic.DefaultConfig()
	off.CastBeforeLoot = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != windgracePlus {
		t.Fatalf("with CastBeforeLoot off the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != castHydra {
		t.Errorf("the +2 would discard the castable Hydra; the heuristic chose %q, want the cast first", got)
	}
}

// A land in hand beside the Hydra is the discard, so the loot keeps its
// price; and a Hydra the window does not offer to cast is ordinary
// fodder.
func TestLootWithOtherFodderIsUnchanged(t *testing.T) {
	h := hydra()
	l := land(cardID(3), 0)
	on, off := heuristic.New(), heuristic.DefaultConfig()
	off.CastBeforeLoot = false
	for _, in := range []aiseat.Input{
		windgraceTable(t, []protocol.CardView{h, l}, h),
		windgraceTable(t, []protocol.CardView{h}),
	} {
		got, want := chose(t, in, decide(t, on, in)), chose(t, in, decide(t, heuristic.NewWithConfig(off), in))
		if got != want {
			t.Errorf("with fodder, or no cast offered, the heuristic chose %q, want %q as before", got, want)
		}
	}
}

// teferiPhaseTable is seat 0 in its main phase with Teferi, Master of Time on
// `loyalty`, offered the +1 and the −3 at a 6/6 the next seat controls.
func teferiPhaseTable(t *testing.T, loyalty int, declared bool) aiseat.Input {
	t.Helper()
	big := creature(cardID(20), 1, "Shredder, Shadow Master", 6, 6)
	big.ManaCost = "{3}{B}{B}"
	minus := protocol.ActivatedAbilityView{Index: 1, Ref: "own:1", Label: "−3: Target creature you don't control phases out.",
		SorcerySpeed: true, LoyaltyCost: loyaltyp(-3), TargetMode: "creature"}
	if declared {
		minus.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, PhasesOut: true}}}
	}
	w := protocol.CardView{
		InstanceID: cardID(1), Name: "Teferi, Master of Time",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Teferi", ManaCost: "{2}{U}{U}",
		KnownByYou: true, Counters: map[string]int{"loyalty": loyalty}, StartingLoyalty: 3,
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: "+1: Draw a card, then discard a card.", SorcerySpeed: true, LoyaltyCost: loyaltyp(1),
				Purpose: &protocol.PurposeView{Draws: 1, Discards: 1}},
			minus,
		},
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHandCount(3)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(w, big), withTurn(21, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), walkerRow(t, w, 0, 1, teferiLoot),
		walkerRow(t, w, 1, -3, teferiPhase+" targeting Shredder, Shadow Master", cardTarget(big.InstanceID)))
}

func TestPhaseOutThatKillsTheWalkerIsNotUsed(t *testing.T) {
	in := teferiPhaseTable(t, 3, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == teferiLoot {
		t.Fatalf("with nothing declared the heuristic chose the +1: the test shows nothing")
	}
	in = teferiPhaseTable(t, 3, true)
	off := heuristic.DefaultConfig()
	off.PricePhaseOut = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == teferiLoot {
		t.Fatalf("with PricePhaseOut off the heuristic chose the +1: the test shows nothing")
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != teferiLoot {
		t.Errorf("the −3 kills Teferi to phase a creature out for a turn; the heuristic chose %q, want the +1", got)
	}
}
