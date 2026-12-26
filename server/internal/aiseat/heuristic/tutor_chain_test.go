package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tutor_chain_test.go — #8471: a tutor's pick prices another tutor below
// what that tutor could find.

var tutorChainOff = func(c *heuristic.Config) { c.TutorPicksSkipTutors = false }

// tutorChainHand is seed 1790003's hand, turn 2, seat 3 (bot179): Gray
// Merchant, Butcher of Malakir, Plague Belcher and a Swamp.
func tutorChainHand() []protocol.CardView {
	merchant := creature(cardID(50), 0, "Gray Merchant of Asphodel", 2, 4, withCost("{3}{B}{B}"))
	butcher := creature(cardID(51), 0, "Butcher of Malakir", 5, 4, withCost("{5}{B}{B}"))
	belcher := creature(cardID(52), 0, "Plague Belcher", 5, 4, withCost("{2}{B}"))
	swamp := manaLand(cardID(53), 0, "Swamp", "Basic Land — Swamp", "{B}")
	return []protocol.CardView{merchant, butcher, belcher, swamp}
}

// Seed 1790003, turn 2, seat 3 (bot179): Demonic Tutor took Diabolic Tutor
// (5.29) over Sheoldred, the Apocalypse (4.72). #8456's keep floor priced
// the fetched tutor as Gray Merchant, the best card already in hand.
func TestDemonicTutorTakesACardOverAnotherTutor(t *testing.T) {
	diabolic := sorcery(cardID(1), 0, "Diabolic Tutor", "{2}{B}{B}", &protocol.PurposeView{SearchesLibrary: true, Tutors: 1})
	sheoldred := creature(cardID(2), 0, "Sheoldred, the Apocalypse", 4, 5, withCost("{2}{B}{B}"))
	in := tutorToHand(t, tutorSpell("Demonic Tutor", "{1}{B}"), "Demonic Tutor — search your library for a card",
		swamps(2, 30), tutorChainHand(), diabolic, sheoldred)
	checkPick(t, in, withConfig(tutorChainOff), "take Diabolic Tutor")
	checkPick(t, in, heuristic.New(), "take Sheoldred, the Apocalypse")
}

// A tutor is still the pick when nothing else is on offer, and the cap
// leaves a creature tutor's body alone.
func TestTutorChainCapNeedsAnotherCard(t *testing.T) {
	diabolic := sorcery(cardID(1), 0, "Diabolic Tutor", "{2}{B}{B}", &protocol.PurposeView{SearchesLibrary: true, Tutors: 1})
	in := tutorToHand(t, tutorSpell("Demonic Tutor", "{1}{B}"), "Demonic Tutor — search your library for a card",
		swamps(2, 30), tutorChainHand(), diabolic)
	checkPick(t, in, heuristic.New(), "take Diabolic Tutor")

	matron := creature(cardID(4), 0, "Goblin Matron", 1, 1, withCost("{2}{R}"))
	matron.Purpose = &protocol.PurposeView{SearchesLibrary: true, Tutors: 1}
	rats := creature(cardID(5), 0, "Typhoid Rats", 1, 1, withCost("{B}"))
	in = tutorToHand(t, tutorSpell("Demonic Tutor", "{1}{B}"), "Demonic Tutor — search your library for a card",
		swamps(2, 30), nil, matron, rats)
	on := chose(t, in, decide(t, heuristic.New(), in))
	off := chose(t, in, decide(t, withConfig(tutorChainOff), in))
	if on != off {
		t.Errorf("a creature tutor's pick changed with the switch: %q on, %q off", on, off)
	}
}
