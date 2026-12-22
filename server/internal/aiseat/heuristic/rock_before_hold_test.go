package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// rock_before_hold_test.go is #7061: in its last main phase, with more
// cards than its maximum hand size, the bot casts a mana rock the
// cleanup would discard when the rock leaves the held instant payable.

func basicOf(id, name, sym string) protocol.CardView {
	return land(id, 0, func(c *protocol.CardView) {
		c.Name = name
		c.TypeLine = "Basic Land — " + name
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: sym}}
	})
}

func rockCard(id, name, cost, produced string) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: name, Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: cost, KnownByYou: true,
		ManaAbilities: []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: produced}},
	}
}

// heldRockTable is 6c66a097-1352 cut down: the bot's own second main phase,
// Plains, Swamp and Island untapped, Mortify held at an opposing Ogre,
// and Sol Ring in a hand of `size` cards (the rest six-drops).
func heldRockTable(t *testing.T, step string, size int) (aiseat.Input, string) {
	return heldRockTableWith(t, step, size, rockCard(cardID(21), "Sol Ring", "{1}", "{C}{C}"))
}

func heldRockTableWith(t *testing.T, step string, size int, ring protocol.CardView) (aiseat.Input, string) {
	t.Helper()
	ogre := creature(cardID(1), 1, "Ogre", 5, 5)
	mortify := myMortify(cardID(20))
	hand := []protocol.CardView{mortify, ring}
	for i := 0; len(hand) < size; i++ {
		hand = append(hand, bigSpell(cardID(40+i)))
	}
	bf := []protocol.CardView{ogre,
		basicOf(cardID(100), "Plains", "{W}"), basicOf(cardID(101), "Swamp", "{B}"), basicOf(cardID(102), "Island", "{U}")}
	for i := range 6 {
		bf = append(bf, basicOf(cardID(110+i), "Island", "{U}"))
		bf[len(bf)-1].Tapped = true
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2)},
		withBattlefield(bf...),
		withTurn(32, 0, step),
	)
	v.Turn.PriorityHolder = 0
	label := "Cast " + ring.Name
	return input(0, v, passMove(0),
		castMove(t, 0, ring.InstanceID, label),
		castMove(t, 0, mortify.InstanceID, "Mortify the Ogre", cardTarget(ogre.InstanceID))), label
}

func TestSolRingTheCleanupWouldDiscardIsCastBesideTheHold(t *testing.T) {
	in, label := heldRockTable(t, "postcombat_main", 9)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != label {
		t.Errorf("the heuristic chose %q (%s), want %q: the cleanup discards it otherwise and Mortify stays payable", got, d.Reason, label)
	}
}

func holdSpendsColours() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldKeepsColours = false
	return heuristic.NewWithConfig(c)
}

func TestSolRingHeldBesideMortifyWithTheSwitchOff(t *testing.T) {
	in, label := heldRockTable(t, "postcombat_main", 9)
	if got := chose(t, in, decide(t, holdSpendsColours(), in)); got == label {
		t.Errorf("with HoldKeepsColours off the heuristic cast %q; the test no longer shows the difference", got)
	}
}

// Mind Stone costs two and makes one: cast, it leaves Mortify one short.
// The hold stands.
func TestARockThatBreaksTheHoldIsNotCast(t *testing.T) {
	stone := rockCard(cardID(21), "Mind Stone", "{2}", "{C}")
	in, label := heldRockTableWith(t, "postcombat_main", 9, stone)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == label {
		t.Errorf("the heuristic cast %q, which leaves Mortify unpayable", got)
	}
}

// a58aa8da-1147 cut down: Glacial Fortress, Island and Shipwreck Marsh
// open (here Plains, Island, Swamp), Archivist of Oghma held with flash,
// Thought Vessel in a hand of ten. Island and Swamp pay the Vessel; the
// Plains and the Vessel pay the Archivist.
func vesselTable(t *testing.T, size int) aiseat.Input {
	t.Helper()
	vessel := rockCard(cardID(21), "Thought Vessel", "{2}", "{C}")
	archivist := creature(cardID(22), 0, "Archivist of Oghma", 2, 2, keywords("flash"), func(c *protocol.CardView) { c.ManaCost = "{1}{W}"; c.TypeLine = "Creature — Halfling Cleric" })
	hand := []protocol.CardView{vessel, archivist}
	for i := 0; len(hand) < size; i++ {
		hand = append(hand, bigSpell(cardID(40+i)))
	}
	bf := []protocol.CardView{creature(cardID(1), 1, "Ogre", 5, 5),
		basicOf(cardID(100), "Plains", "{W}"), basicOf(cardID(101), "Island", "{U}"), basicOf(cardID(102), "Swamp", "{B}")}
	for i := range 6 {
		bf = append(bf, basicOf(cardID(110+i), "Island", "{U}"))
		bf[len(bf)-1].Tapped = true
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2)},
		withBattlefield(bf...), withTurn(26, 0, "postcombat_main"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, vessel.InstanceID, "Cast Thought Vessel"), castMove(t, 0, archivist.InstanceID, "Cast Archivist of Oghma"))
}

func TestThoughtVesselIsCastBesideAHeldFlashCreature(t *testing.T) {
	in := vesselTable(t, 10)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Thought Vessel" {
		t.Errorf("the heuristic chose %q (%s), want Thought Vessel cast: the cleanup discards it otherwise and the Archivist stays payable", got, d.Reason)
	}
	if got := chose(t, in, decide(t, holdSpendsColours(), in)); got == "Cast Thought Vessel" {
		t.Errorf("with HoldKeepsColours off the heuristic cast the Vessel; the test no longer shows the difference")
	}
}

// With room in hand the cleanup discards nothing. Under
// Config.RockBeforeAnyHold the Vessel is still cast, since its own mana
// keeps the Archivist payable (judged17's `judged-306ddbea-988-s0`);
// with the switch off only the cleanup's discard releases it.
func TestThoughtVesselWithRoomInHand(t *testing.T) {
	in := vesselTable(t, 6)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Cast Thought Vessel" {
		t.Errorf("the heuristic chose %q (%s) with room in hand, want the Vessel: its mana keeps the Archivist payable", chose(t, in, d), d.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.RockBeforeAnyHold = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got == "Cast Thought Vessel" {
		t.Errorf("with RockBeforeAnyHold off the heuristic cast the Vessel with room in hand; only the cleanup's discard releases it")
	}
}

// 1cc7bb6b-1525 as filed: Island and Swamp open, Infernal Grasp held at
// an opposing threat, Sol Ring in a hand of nine. The Island pays Sol
// Ring; the Swamp and its {C}{C} pay Infernal Grasp.
func TestSolRingBesideInfernalGraspOnTwoLands(t *testing.T) {
	ogre := creature(cardID(1), 1, "Ogre", 5, 5)
	grasp := spell(cardID(20), 0, "Infernal Grasp", "{1}{B}")
	grasp.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	ring := rockCard(cardID(21), "Sol Ring", "{1}", "{C}{C}")
	hand := []protocol.CardView{grasp, ring}
	for i := 0; len(hand) < 9; i++ {
		hand = append(hand, bigSpell(cardID(40+i)))
	}
	bf := []protocol.CardView{ogre, basicOf(cardID(100), "Island", "{U}"), basicOf(cardID(101), "Swamp", "{B}")}
	for i := range 7 {
		bf = append(bf, basicOf(cardID(110+i), "Plains", "{W}"))
		bf[len(bf)-1].Tapped = true
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2)},
		withBattlefield(bf...), withTurn(32, 0, "postcombat_main"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0), castMove(t, 0, ring.InstanceID, "Cast Sol Ring"),
		castMove(t, 0, grasp.InstanceID, "Infernal Grasp the Ogre", cardTarget(ogre.InstanceID)))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Sol Ring" {
		t.Errorf("the heuristic chose %q (%s), want Sol Ring cast beside the held Infernal Grasp", got, d.Reason)
	}
	if got := chose(t, in, decide(t, holdSpendsColours(), in)); got == "Cast Sol Ring" {
		t.Errorf("with HoldKeepsColours off the heuristic cast Sol Ring; the test no longer shows the difference")
	}
}
