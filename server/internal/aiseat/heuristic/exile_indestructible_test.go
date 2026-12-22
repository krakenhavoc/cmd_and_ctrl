package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exile_indestructible_test.go is #7088's Config.ExileIgnoresIndestructible:
// PriceWastedTargets' indestructible discount is for a spell that may only
// destroy, and an exile removes an indestructible permanent (CR 702.12b).

func exileBlindToIndestructible() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.ExileIgnoresIndestructible = false
	return heuristic.NewWithConfig(c)
}

// myUnmaking is the bot's Anguished Unmaking: removal that declares it
// exiles.
func myUnmaking(id string) protocol.CardView {
	c := spell(id, 0, "Anguished Unmaking", "{1}{W}{B}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true}
	return c
}

// 52012 A T8: Anguished Unmaking goes at the opponent's indestructible
// Purphoros, not at a smaller permanent at another seat; Krosan Grip,
// which only declares that it removes, still prefers the smaller one.
func TestExileRemovalTakesTheIndestructibleGod(t *testing.T) {
	god := creature(cardID(1), 1, "Purphoros", 6, 5, func(c *protocol.CardView) {
		c.Abilities = []string{"indestructible"}
	})
	bear := creature(cardID(2), 2, "Bear", 3, 3)
	unmaking, grip := cardID(20), cardID(21)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myUnmaking(unmaking), myGrip(grip))), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{god, bear}, manaLands(3, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0),
		castMove(t, 0, unmaking, "Unmake the God", cardTarget(god.InstanceID)),
		castMove(t, 0, unmaking, "Unmake the Bear", cardTarget(bear.InstanceID)))
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != "Unmake the God" {
		t.Errorf("the heuristic chose %q, want the exile at the God", got)
	}
	if got := chose(t, in, decide(t, exileBlindToIndestructible(), in)); got != "Unmake the Bear" {
		t.Errorf("with ExileIgnoresIndestructible off the heuristic chose %q; the test no longer shows the difference", got)
	}
	gin := input(0, v, passMove(0),
		castMove(t, 0, grip, "Grip the God", cardTarget(god.InstanceID)),
		castMove(t, 0, grip, "Grip the Bear", cardTarget(bear.InstanceID)))
	if got := chose(t, gin, decide(t, noHoldRemoval(), gin)); got != "Grip the Bear" {
		t.Errorf("the heuristic chose %q for Krosan Grip, want the Bear it can remove", got)
	}
	on := rankValue(t, noHoldRemoval(), gin, "Grip the God")
	off := rankValue(t, exileBlindToIndestructible(), gin, "Grip the God")
	if on != off {
		t.Errorf("Grip at the God priced %.3f with the switch and %.3f without; a destroy should not change", on, off)
	}
}

// myRoil is the bot's Into the Roil: removal that declares it bounces.
func myRoil(id string) protocol.CardView {
	c := spell(id, 0, "Into the Roil", "{1}{U}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByBounce: true}
	return c
}

// #7088's bounce half: Into the Roil returns an indestructible Purphoros
// to its owner's hand (CR 702.12b), so it goes at the God over a smaller
// creature, and with Config.BounceIgnoresIndestructible off it does not.
func TestBounceRemovalTakesTheIndestructibleGod(t *testing.T) {
	god := creature(cardID(1), 1, "Purphoros", 6, 5, func(c *protocol.CardView) {
		c.Abilities = []string{"indestructible"}
	})
	bear := creature(cardID(2), 2, "Bear", 3, 3)
	roil := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myRoil(roil))), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{god, bear}, manaLands(3, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0),
		castMove(t, 0, roil, "Roil the God", cardTarget(god.InstanceID)),
		castMove(t, 0, roil, "Roil the Bear", cardTarget(bear.InstanceID)))
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != "Roil the God" {
		t.Errorf("the heuristic chose %q, want the bounce at the God", got)
	}
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.BounceIgnoresIndestructible = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got != "Roil the Bear" {
		t.Errorf("with BounceIgnoresIndestructible off the heuristic chose %q; the test no longer shows the difference", got)
	}
}
