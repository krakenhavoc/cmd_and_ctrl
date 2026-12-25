package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tutor_hand_test.go — #8068: a tutor to hand or top prices its pick as a
// card in hand.

var tutorByCardValue = func(c *heuristic.Config) { c.TutorPicksByHand = false }

// tutorToHand is seat 0's search window for tutor (on the stack, declaring
// Tutors) over opts, with bf on the battlefield and hand in hand.
func tutorToHand(t *testing.T, tutor protocol.CardView, reason string, bf, hand []protocol.CardView, opts ...protocol.CardView) aiseat.Input {
	t.Helper()
	ch := libraryChoice("tutor", reason, 0, 1, opts...)
	ch.Kind = "search_library"
	ch.Source = tutor.InstanceID
	seats := []protocol.PlayerView{newSeat(0, withLibrary(opts...), withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)}
	in := input(0, newView(seats, withBattlefield(bf...), withTurn(1, 0, "precombat_main"), withStack(tutor), withChoice(ch)))
	for _, o := range opts {
		in.Moves = append(in.Moves, choiceMove(t, 0, ch.ID, "take "+o.Name, ids(o.InstanceID)))
	}
	return in
}

func tutorSpell(name, cost string) protocol.CardView {
	return sorcery(cardID(90), 0, name, cost, &protocol.PurposeView{SearchesLibrary: true, Tutors: 1})
}

// Seed 8501000, turn 1, seat 2 (bot85): Personal Tutor on one Island with
// Exotic Orchard in hand and nothing on the table to wipe put a seven-mana
// Kindred Dominance on top of the library, over Diabolic Tutor.
func TestPersonalTutorTakesACastableCardOverASevenDropWipe(t *testing.T) {
	kindred := sorcery(cardID(1), 0, "Kindred Dominance", "{5}{B}{B}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}})
	diabolic := sorcery(cardID(2), 0, "Diabolic Tutor", "{2}{B}{B}", &protocol.PurposeView{SearchesLibrary: true, Tutors: 1})
	machinations := sorcery(cardID(3), 0, "Dimir Machinations", "{2}{B}", &protocol.PurposeView{SearchesLibrary: true})
	orchard := manaLand(cardID(20), 0, "Exotic Orchard", "Land", "{B}")
	in := tutorToHand(t, tutorSpell("Personal Tutor", "{U}"), "Personal Tutor — a sorcery card",
		islands(1), []protocol.CardView{orchard}, kindred, diabolic, machinations)
	checkPick(t, in, withConfig(tutorByCardValue), "take Kindred Dominance")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "take Kindred Dominance" {
		t.Errorf("the bot chose %q, want a card it can cast sooner", got)
	}
}

// Seed 8500100, turn 2, seat 0 (bot85): Demonic Tutor on three sources
// with no land in hand took Myr Battlesphere (seven mana) over the land
// that is its next drop.
func TestDemonicTutorTakesTheLandDropOverASevenDrop(t *testing.T) {
	sphere := creature(cardID(1), 0, "Myr Battlesphere", 4, 7, withCost("{7}"))
	sphere.TypeLine = "Artifact Creature — Myr Construct"
	brass := manaLand(cardID(2), 0, "City of Brass", "Land", "{W|U|B|R|G}")
	bf := swamps(2, 30)
	elf := creature(cardID(40), 0, "Elvish Mystic", 1, 1, withCost("{G}"))
	elf.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{G}"}}
	bf = append(bf, elf)
	hand := []protocol.CardView{removalSpell(cardID(50), "Putrefy", "{1}{B}{G}", "creature", nil)}
	in := tutorToHand(t, tutorSpell("Demonic Tutor", "{1}{B}"), "Demonic Tutor — search your library for a card",
		bf, hand, sphere, brass)
	checkPick(t, in, withConfig(tutorByCardValue), "take Myr Battlesphere")
	checkPick(t, in, heuristic.New(), "take City of Brass")
	// With the lands for it in hand, the Battlesphere is the card.
	var lands []protocol.CardView
	for i := range 4 {
		lands = append(lands, manaLand(cardID(60+i), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	}
	in = tutorToHand(t, tutorSpell("Demonic Tutor", "{1}{B}"), "Demonic Tutor — search your library for a card",
		bf, append(hand, lands...), sphere, brass)
	checkPick(t, in, heuristic.New(), "take Myr Battlesphere")
}

// Seed 8503001, turn 2, seat 3 (bot85): Vampiric Tutor with three lands in
// hand took Overgrown Tomb over a spell it could cast.
func TestVampiricTutorTakesASpellOverASpareLand(t *testing.T) {
	tomb := manaLand(cardID(1), 0, "Overgrown Tomb", "Land — Swamp Forest", "{B|G}")
	bear := creature(cardID(2), 0, "Icetill Explorer", 2, 4, withCost("{2}{G}{G}"))
	var hand []protocol.CardView
	for i := range 3 {
		hand = append(hand, manaLand(cardID(60+i), 0, "Forest", "Basic Land — Forest", "{G}"))
	}
	forest := []protocol.CardView{manaLand(cardID(30), 0, "Forest", "Basic Land — Forest", "{G}")}
	in := tutorToHand(t, tutorSpell("Vampiric Tutor", "{B}"), "Vampiric Tutor — search your library for a card",
		forest, hand, tomb, bear)
	checkPick(t, in, heuristic.New(), "take Icetill Explorer")
}

// A land-only search keeps the search pricing, and a search onto the
// battlefield is not a tutor to hand.
func TestTutorPicksByHandLeavesOtherSearches(t *testing.T) {
	kindred := sorcery(cardID(1), 0, "Kindred Dominance", "{5}{B}{B}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}})
	diabolic := sorcery(cardID(2), 0, "Diabolic Tutor", "{2}{B}{B}", &protocol.PurposeView{SearchesLibrary: true, Tutors: 1})
	machinations := sorcery(cardID(3), 0, "Dimir Machinations", "{2}{B}", &protocol.PurposeView{SearchesLibrary: true})
	field := sorcery(cardID(90), 0, "Field Search", "{G}", &protocol.PurposeView{SearchesLibrary: true, Tutors: 1, TutorsOntoBattlefield: 1})
	in := tutorToHand(t, field, "Field Search — a card", islands(1), nil, kindred, diabolic, machinations)
	checkPick(t, in, heuristic.New(), "take Kindred Dominance")
}
