package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opposing_loss_untapped_test.go is Config.OpposingLossUntapped (data70,
// opposing_loss_untapped.go): removal at an opponent's tapped mana rock
// prices the rock at what it is worth untapped.

func opposingLossTapped() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.OpposingLossUntapped = false })
}

// sealTable is seed 7007100's round 5 (data70) cut down: the bot's main
// phase with Seal of Cleansing on the battlefield, and the opponent's Sol
// Ring, tapped on its own turn, beside its Wayfarer's Bauble.
func sealTable(t *testing.T, ring protocol.CardView) aiseat.Input {
	t.Helper()
	seal := sealOfCleansing(cardID(1))
	bauble := wayfarersBauble(cardID(3), 1)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withHandCount(7))},
		withBattlefield(append([]protocol.CardView{seal, ring, bauble}, manaLands(3, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"))
	return input(0, v, passMove(0),
		sealMove(t, seal.InstanceID, ring.InstanceID, "Sol Ring"),
		sealMove(t, seal.InstanceID, bauble.InstanceID, "Wayfarer's Bauble"))
}

// The miss: the tapped Sol Ring was priced at TappedManaSource, so the
// Seal went at the Bauble, a one-shot that sacrifices itself. The Ring
// untaps on its controller's next turn and makes two mana every turn.
func TestSealTakesTheOpponentsTappedSolRingOverABauble(t *testing.T) {
	in := sealTable(t, tappedRing())
	const atRing = "Seal of Cleansing: " + sealLabel + " targeting Sol Ring"
	if got := chose(t, in, decide(t, opposingLossTapped(), in)); got == atRing {
		t.Fatalf("with OpposingLossUntapped off it chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != atRing {
		t.Errorf("chose %q, want the Seal at the opponent's tapped Sol Ring", got)
	}
	if heuristic.BaselineConfig().OpposingLossUntapped {
		t.Error("BaselineConfig must price the loss as before")
	}
}

// An untapped rock and a creature price as they did.
func TestOpposingLossUntappedLeavesUntappedRocksAndCreaturesAlone(t *testing.T) {
	label := "Seal of Cleansing: " + sealLabel + " targeting Sol Ring"
	in := sealTable(t, solRing(cardID(2), 1))
	if on, off := rankValue(t, heuristic.New(), in, label), rankValue(t, opposingLossTapped(), in, label); on != off {
		t.Errorf("the Seal at an untapped Sol Ring: %.3f with the switch, %.3f without; want the same", on, off)
	}
	elf := creature(cardID(4), 1, "Llanowar Elves", 1, 1, tapped())
	bw := beastWithin(cardID(5))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(bw)), newSeat(1)},
		withBattlefield(append([]protocol.CardView{elf}, manaLands(3, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"))
	in = input(0, v, passMove(0), castMove(t, 0, bw.InstanceID, "Beast Within the Elves", cardTarget(elf.InstanceID)))
	if on, off := rankValue(t, heuristic.New(), in, "Beast Within the Elves"), rankValue(t, opposingLossTapped(), in, "Beast Within the Elves"); on != off {
		t.Errorf("Beast Within at a tapped 1/1: %.3f with the switch, %.3f without; want the same", on, off)
	}
}

func tappedRing() protocol.CardView {
	c := solRing(cardID(2), 1)
	c.Tapped = true
	return c
}
