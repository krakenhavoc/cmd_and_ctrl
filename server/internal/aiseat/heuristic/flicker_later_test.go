package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const wandererPlus = "The Eternal Wanderer: +1: Exile up to one target artifact or creature. Return that card to the battlefield under its owner's control at the beginning of that player's next end step."

// wandererTable is seat 0 in its main phase with The Eternal Wanderer on 5
// loyalty, offered her +1 on seat 1's Elesh Norn, Grand Cenobite or on
// seat 2's 3/3 Beast token (#7877). declared is whether the +1 declares
// its delayed return (TargetPurpose.FlickersLater).
func wandererTable(t *testing.T, declared bool) aiseat.Input {
	t.Helper()
	norn := creature(cardID(20), 1, "Elesh Norn, Grand Cenobite", 4, 7)
	norn.ManaCost = "{5}{W}{W}"
	norn.TypeLine = "Legendary Creature — Phyrexian Praetor"
	beast := creature(cardID(21), 2, "Beast", 3, 3)
	beast.IsToken = true
	beast.TypeLine = "Token Creature — Beast"
	plus := protocol.ActivatedAbilityView{Index: 0, Ref: "own:0", Label: "+1: Exile up to one target artifact or creature. Return that card to the battlefield under its owner's control at the beginning of that player's next end step.",
		SorcerySpeed: true, LoyaltyCost: loyaltyp(1), TargetMode: "permanent"}
	if declared {
		plus.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, FlickersLater: true}}}
	}
	w := protocol.CardView{
		InstanceID: cardID(1), Name: "The Eternal Wanderer",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker", ManaCost: "{4}{W}{W}",
		KnownByYou: true, Counters: map[string]int{"loyalty": 5}, StartingLoyalty: 5,
		ActivatedAbilities: []protocol.ActivatedAbilityView{plus},
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHandCount(3)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(w, norn, beast), withTurn(21, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0),
		walkerRow(t, w, 0, 1, wandererPlus+" targeting Elesh Norn, Grand Cenobite", cardTarget(norn.InstanceID)),
		walkerRow(t, w, 0, 1, wandererPlus+" targeting Beast", cardTarget(beast.InstanceID)))
}

// TestDelayedFlickerIsNotRemovalForGood is #7877: Elesh Norn exiled by the
// Wanderer's +1 is back at her owner's next end step, while a token never
// comes back (CR 111.7). Priced as removal, the bigger creature wins.
func TestDelayedFlickerIsNotRemovalForGood(t *testing.T) {
	const onNorn = wandererPlus + " targeting Elesh Norn, Grand Cenobite"
	const onBeast = wandererPlus + " targeting Beast"
	in := wandererTable(t, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != onNorn {
		t.Fatalf("with nothing declared the heuristic chose %q, want the +1 on Elesh Norn: the test shows nothing", got)
	}
	in = wandererTable(t, true)
	off := heuristic.DefaultConfig()
	off.PriceDelayedFlickers = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != onNorn {
		t.Fatalf("with PriceDelayedFlickers off the heuristic chose %q, want the +1 on Elesh Norn: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != onBeast {
		t.Errorf("Elesh Norn returns at her owner's end step and the token never does; the heuristic chose %q, want the +1 on the Beast token", got)
	}
}
