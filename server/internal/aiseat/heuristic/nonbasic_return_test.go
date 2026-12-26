package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// nonbasic_return_test.go — #8369 (judged83 T2-05, seed 8383207 round 6):
// every land returned to Wonderscape Sage was priced +0.60, so the bot
// returned a basic Forest and discarded an Island when a tapped Urza's
// Tower draws without the discard.

// sageReturnInput is seat 0's main phase, land drop used, with the Sage
// untapped, an untapped Forest, a tapped Forest, a tapped Urza's Tower and
// an untapped Urza's Mine, and a hand of an Island and a Strike. One Sage
// activation is offered per land, in that order.
func sageReturnInput(t *testing.T) aiseat.Input {
	t.Helper()
	forest, tappedForest := planForest(cardID(1)), planForest(cardID(2))
	tappedForest.Tapped = true
	tower := land(cardID(3), 0)
	tower.Name, tower.TypeLine, tower.Tapped = "Urza's Tower", "Land — Urza's Tower", true
	mine := land(cardID(4), 0)
	mine.Name, mine.TypeLine = "Urza's Mine", "Land — Urza\u2019s Mine"
	island := land(cardID(30), 0)
	island.Name, island.TypeLine = "Island", "Basic Land — Island"
	bf := []protocol.CardView{forest, tappedForest, tower, mine, sageCard(cardID(5)), creature(cardID(20), 1, "Bear", 2, 2)}
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(island, strike(cardID(31))), func(p *protocol.PlayerView) { p.LandsPlayedThisTurn = 1 }),
		newSeat(1, withLife(30)),
	}, withTurn(6, 0, "precombat_main"), withBattlefield(bf...))
	in := input(0, v, passMove(0))
	for _, l := range []protocol.CardView{forest, tappedForest, tower, mine} {
		in.Moves = append(in.Moves, activate(t, 0, cardID(5), "Sage (returning "+l.Name+map[bool]string{true: ", tapped"}[l.Tapped]+")",
			map[string]any{"return_ids": []string{l.InstanceID}}))
	}
	return in
}

func TestSageReturnsTheLandThatSkipsTheDiscard(t *testing.T) {
	in := sageReturnInput(t)
	on := heuristic.New()
	off := withConfig(func(c *heuristic.Config) { c.ReturnReadsNonbasicDiscard = false })
	for _, m := range in.Moves[1:] {
		t.Logf("%s: off %.2f, on %.2f", m.Label, rankValue(t, off, in, m.Label), rankValue(t, on, in, m.Label))
	}
	if got := chose(t, in, decide(t, off, in)); got != "Sage (returning Forest)" {
		t.Fatalf("back-out: with the switch off chose %q; want the first variant, the basic Forest", got)
	}
	if got := chose(t, in, decide(t, on, in)); got != "Sage (returning Urza's Tower, tapped)" {
		t.Errorf("chose %q; want the tapped Urza's Tower, which draws without the discard", got)
	}
	// The untapped Mine skips the discard too, behind the tapped Tower.
	mine, tower := rankValue(t, on, in, "Sage (returning Urza's Mine)"), rankValue(t, on, in, "Sage (returning Urza's Tower, tapped)")
	forest := rankValue(t, on, in, "Sage (returning Forest, tapped)")
	if !(tower > mine && mine > forest) {
		t.Errorf("tapped Tower %.2f, untapped Mine %.2f, tapped Forest %.2f; want them in that order", tower, mine, forest)
	}
}
