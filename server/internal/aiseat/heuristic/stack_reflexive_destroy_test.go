package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_reflexive_destroy_test.go is #9680, read under Config.StackActivatedRemoval (#9574).

func noReflexiveDestroy() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.StackActivatedRemoval = false
	return heuristic.NewWithConfig(c)
}

// reflexiveDestroyWindow is judged120's seed 12012405, turn 8, at a
// Two-Headed Giant table: seat 1, the bot's teammate, made Grist, the Hunger
// Tide's −2 sacrifice, and its reflexive "destroy target creature or
// planeswalker" is on the stack at seat 2's Ghalta. The bot (seat 0) holds
// Generous Gift. ghalta changes the pick: "ghalta", an indestructible
// Ghalta, or a land (which Grist can't destroy). graveyard puts Grist in
// the graveyard, its last loyalty spent.
func reflexiveDestroyWindow(t *testing.T, pick string, graveyard bool) aiseat.Input {
	t.Helper()
	var opts []cardOpt
	if pick == "indestructible" {
		opts = append(opts, keywords("indestructible"))
	}
	ghalta := creature(cardID(1), 2, "Ghalta, Stampede Tyrant", 12, 12, opts...)
	ghalta.ManaCost, ghalta.TypeLine = "{5}{G}{G}{G}", "Legendary Creature — Elder Dinosaur"
	if pick == "land" {
		// A land is no legal pick of Grist's, but the read must not
		// count one as destroyed if the wire ever shows it.
		ghalta = protocol.CardView{InstanceID: cardID(1), Name: "Gaea's Cradle", Owner: seatID(2).String(), Controller: seatID(2).String(),
			TypeLine: "Legendary Land", KnownByYou: true}
	}
	label := "−2: You may sacrifice a creature. When you do, destroy target creature or planeswalker."
	purpose := &protocol.PurposeView{SacrificePayoff: &protocol.SacrificePayoffView{DestroysCreatureOrPlaneswalker: true}}
	grist := protocol.CardView{InstanceID: cardID(2), Name: "Grist, the Hunger Tide", Owner: seatID(1).String(), Controller: seatID(1).String(),
		TypeLine: "Legendary Planeswalker — Grist", ManaCost: "{1}{B}{G}", KnownByYou: true, Counters: map[string]int{"loyalty": 1}}
	grist.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: label, Purpose: purpose}}
	loyalty := -2
	grist.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 1, Label: label, LoyaltyCost: &loyalty, Purpose: purpose}}
	item := protocol.StackItemView{ID: "item-grist", Kind: "triggered", SourceCardID: grist.InstanceID,
		Controller: seatID(1).String(), Owner: seatID(1).String(),
		Label:   "Grist, the Hunger Tide — destroy target creature or planeswalker",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: ghalta.InstanceID}}}
	gift := spell(cardID(20), 0, "Generous Gift", "{2}{W}")
	gift.TypeLine = "Instant"
	gift.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	seats := teamSeats(26, 23)
	seats[0].Hand.Cards = []protocol.CardView{gift}
	onBoard := []protocol.CardView{ghalta, grist}
	if graveyard {
		grist.ActivatedAbilities, grist.Counters = nil, nil
		onBoard = onBoard[:1]
		withGraveyard(grist)(&seats[1])
	}
	v := newView(seats,
		withBattlefield(append(onBoard, manaLands(3, 0, 100)...)...),
		withStackItems(item),
		withTurn(8, 1, "precombat_main"))
	return input(0, v, passMove(0), castMove(t, 0, gift.InstanceID, "Cast Generous Gift targeting "+ghalta.Name, cardTarget(ghalta.InstanceID)))
}

// The bot keeps Generous Gift when its teammate's Grist trigger already
// destroys Ghalta, with Grist on the battlefield or already in the
// graveyard.
func TestNoRemovalAtAPickAReflexiveDestroyTakes(t *testing.T) {
	for _, graveyard := range []bool{false, true} {
		in := reflexiveDestroyWindow(t, "ghalta", graveyard)
		if got := chose(t, in, decide(t, noReflexiveDestroy(), in)); got == "Pass priority" {
			t.Fatalf("graveyard=%v: with the switch off the heuristic passed; the test shows nothing", graveyard)
		}
		d := decide(t, heuristic.New(), in)
		if got := chose(t, in, d); got != "Pass priority" {
			t.Errorf("graveyard=%v: chose %q (%q), want Generous Gift kept", graveyard, got, d.Reason)
		}
	}
	if heuristic.BaselineConfig().StackActivatedRemoval {
		t.Fatal("baseline must read the stack as before")
	}
}

// An indestructible Ghalta survives the destroy, and a land is nothing
// Grist destroys, so the switch changes nothing there.
func TestReflexiveDestroyLeavesWhatItCantDestroy(t *testing.T) {
	for _, pick := range []string{"indestructible", "land"} {
		in := reflexiveDestroyWindow(t, pick, false)
		on := chose(t, in, decide(t, heuristic.New(), in))
		off := chose(t, in, decide(t, noReflexiveDestroy(), in))
		if on != off {
			t.Errorf("%s: chose %q, want %q as with the switch off", pick, on, off)
		}
	}
}
