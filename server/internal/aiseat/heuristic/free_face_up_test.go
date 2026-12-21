package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6764, round 13: Zimone, Mystery Unraveler's second landfall asks
// "you may turn a permanent you control face up", for free. The bot chose
// nothing 8 of 8 times. It now turns its manifested creature up, and with
// the switch off it still chooses nothing, so the test shows the
// difference.
func TestZimoneTurnsTheManifestFaceUp(t *testing.T) {
	zimone := creature(cardID(1), 0, "Zimone, Mystery Unraveler", 3, 3)
	manifest := creature(cardID(2), 0, "Hauntwoods Shrieker", 2, 2, func(c *protocol.CardView) {
		c.FaceDown, c.FaceVisible, c.FaceDownKind = true, true, "manifested"
		c.ManaCost = "{1}{G}{G}"
	})
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(zimone, manifest),
		withTurn(6, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "zimone", Kind: "own_permanents", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: zimone.InstanceID, Reason: "Zimone — you may turn a permanent you control face up",
			Options: []protocol.CardView{manifest}, ChooseMax: 1,
		}))
	in := input(0, v,
		choiceMove(t, 0, "zimone", "choose nothing", map[string]any{}),
		choiceMove(t, 0, "zimone", "turn it up", map[string]any{"card_ids": []string{manifest.InstanceID}}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "turn it up" {
		t.Errorf("the heuristic chose %q, want the manifest turned face up", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceFreeFaceUp = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "choose nothing" {
		t.Errorf("with PriceFreeFaceUp off the heuristic chose %q; the test no longer shows the difference", got)
	}
}
