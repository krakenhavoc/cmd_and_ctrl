package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// bare_mode_removal_test.go is #6849's Config.BareModesRemove: a modal
// removal mode that declares no purpose of its own, read with the card's.

func noBareModes() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.BareModesRemove = false
	return heuristic.NewWithConfig(c)
}

// myAbrade is Abrade as the catalog declares it: "remove" on the card, a
// damage purpose on its first mode and none on "Destroy target artifact."
func myAbrade(id string) protocol.CardView {
	c := spell(id, 0, "Abrade", "{1}{R}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	c.Modes = &protocol.ModeSpecView{Min: 1, Max: 1, Options: []protocol.ModeOptionView{
		{Label: "Abrade deals 3 damage to target creature.", Purpose: &protocol.PurposeView{
			Targets: &[]protocol.TargetPurposeView{{Damage: 3}}}},
		{Label: "Destroy target artifact."},
	}}
	return c
}

func abradeMove(t *testing.T, id, label string, mode int, target string) legal.Move {
	m := castMove(t, 0, id, label)
	m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "modes": []int{mode},
		"targets": []map[string]any{{"kind": "card", "id": target, "mode": 0}}})
	return m
}

// M2 30226: the bot's own Sol Ring is the only artifact. Abrade's
// artifact mode at it is a loss and is not cast; with the switch off it
// is priced as a pump and cast.
func TestAbradeDoesNotDestroyItsOwnSolRing(t *testing.T) {
	ring := solRing(cardID(1), 0)
	id := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myAbrade(id))), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{ring}, manaLands(2, 0, 100)...)...),
		withTurn(3, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0), abradeMove(t, id, "Abrade the Sol Ring", 1, ring.InstanceID))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep Abrade", got)
	}
	if got := chose(t, in, decide(t, noBareModes(), in)); got == "Pass priority" {
		t.Errorf("with BareModesRemove off the heuristic passed; the test no longer shows the difference")
	}
}

// An opponent's artifact is still destroyed, priced as it was.
func TestAbradeStillDestroysAnOpposingArtifact(t *testing.T) {
	ring := solRing(cardID(1), 0)
	theirs := solRing(cardID(2), 1)
	id := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myAbrade(id))), newSeat(1)},
		withBattlefield(append([]protocol.CardView{ring, theirs}, manaLands(2, 0, 100)...)...),
		withTurn(3, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0),
		abradeMove(t, id, "Abrade my Sol Ring", 1, ring.InstanceID),
		abradeMove(t, id, "Abrade their Sol Ring", 1, theirs.InstanceID))
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != "Abrade their Sol Ring" {
		t.Errorf("the heuristic chose %q, want the opposing Sol Ring", got)
	}
	const theirsLabel = "Abrade their Sol Ring"
	if on, off := rankValue(t, heuristic.New(), in, theirsLabel), rankValue(t, noBareModes(), in, theirsLabel); on != off {
		t.Errorf("Abrade at the opposing Sol Ring priced %.3f, want %.3f as before", on, off)
	}
}

// A bare mode that aims at "you control" (a charm's counter mode) keeps
// the flat price of a pick of its own permanent.
func TestABareModeAimedAtItsOwnSideKeepsItsPrice(t *testing.T) {
	bear := creature(cardID(1), 0, "Bear", 2, 2)
	id := cardID(20)
	c := spell(id, 0, "Warg Tactics", "{1}{G}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	c.Modes = &protocol.ModeSpecView{Min: 1, Max: 1, Options: []protocol.ModeOptionView{
		{Label: "Destroy target creature with flying."},
		{Label: "Put a +1/+1 counter on target creature you control."},
	}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1)},
		withBattlefield(append([]protocol.CardView{bear}, manaLands(2, 0, 100)...)...),
		withTurn(3, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0), abradeMove(t, id, "Counter on the Bear", 1, bear.InstanceID))
	const lbl = "Counter on the Bear"
	if on, off := rankValue(t, heuristic.New(), in, lbl), rankValue(t, noBareModes(), in, lbl); on != off {
		t.Errorf("the counter mode at its own Bear priced %.3f, want %.3f as before", on, off)
	}
}
