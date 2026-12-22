package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// bounce_modes_test.go is #7088's mode half
// (Config.BounceModesIgnoreIndestructible): a modal spell's bounce mode
// declares RemovesByBounce on the mode, so its pick of an indestructible
// permanent keeps the whole price, while the card's destroy mode still
// takes the indestructible discount.

// myCrosisCharm is the bot's Crosis's Charm: a bounce mode that declares it
// bounces, and a destroy mode that declares nothing of its own.
func myCrosisCharm(id string) protocol.CardView {
	c := spell(id, 0, "Crosis's Charm", "{U}{B}{R}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	c.Modes = &protocol.ModeSpecView{Min: 1, Max: 1, Options: []protocol.ModeOptionView{
		{Label: "Return target permanent to its owner's hand.", Purpose: &protocol.PurposeView{RemovesByBounce: true}},
		{Label: "Destroy target nonblack creature. It can't be regenerated."},
		{Label: "Destroy target artifact."},
	}}
	return c
}

func charmCast(t *testing.T, id, label string, mode int, pick string) legal.Move {
	t.Helper()
	m := castMove(t, 0, id, label)
	m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "modes": []int{mode},
		"targets": []map[string]any{{"kind": "card", "id": pick, "mode": 0}}})
	return m
}

func blindToBounceModes() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.BounceModesIgnoreIndestructible = false
	return heuristic.NewWithConfig(c)
}

// 52012 A's Purphoros, answered by a charm's bounce mode: the bounce goes
// at the indestructible God over a smaller creature (CR 702.12b names only
// destroy and lethal damage). The destroy mode at the God keeps its
// discount, switch or no switch.
func TestCharmBounceModeTakesTheIndestructibleGod(t *testing.T) {
	god := creature(cardID(1), 1, "Purphoros", 6, 5, func(c *protocol.CardView) {
		c.Abilities = []string{"indestructible"}
	})
	bear := creature(cardID(2), 2, "Bear", 3, 3)
	charm := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myCrosisCharm(charm))), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{god, bear}, manaLands(3, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0),
		charmCast(t, charm, "Bounce the God", 0, god.InstanceID),
		charmCast(t, charm, "Bounce the Bear", 0, bear.InstanceID),
		charmCast(t, charm, "Destroy the God", 1, god.InstanceID))
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != "Bounce the God" {
		t.Errorf("the heuristic chose %q, want the bounce mode at the God", got)
	}
	if got := chose(t, in, decide(t, blindToBounceModes(), in)); got == "Bounce the God" {
		t.Errorf("with BounceModesIgnoreIndestructible off the heuristic still chose %q; the test no longer shows the difference", got)
	}
	bounce := rankValue(t, noHoldRemoval(), in, "Bounce the God")
	destroy := rankValue(t, noHoldRemoval(), in, "Destroy the God")
	if !(bounce > destroy) {
		t.Errorf("the bounce at the God priced %.3f, the destroy %.3f; want the bounce above", bounce, destroy)
	}
	if on, off := destroy, rankValue(t, blindToBounceModes(), in, "Destroy the God"); on != off {
		t.Errorf("the destroy mode at the God priced %.3f with the switch and %.3f without; a destroy should not change", on, off)
	}
}
