package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tutor_reanimation_test.go — #8528: a tutor to hand prices a reanimation
// spell by the creature card it would return from the bot's graveyard.

// razakethSearch is bot194's seed 19400000 turn 12 in small: Razaketh's
// search for a card to hand, on five Swamps, with the given graveyard and
// hand, offering Grave Titan and Dread Return.
func razakethSearch(t *testing.T, life int, yard, hand []protocol.CardView) aiseat.Input {
	t.Helper()
	titan := creature(cardID(1), 0, "Grave Titan", 6, 6, withCost("{4}{B}{B}"), withAbilities("deathtouch"))
	dread := sorcery(cardID(2), 0, "Dread Return", "{2}{B}{B}", reanimateBack)
	seat := newSeat(0, withHand(hand...), withLife(life), withGraveyard(yard...))
	ch := libraryChoice("razaketh", "Razaketh, the Foulblooded — a card, to hand", 1, 1, titan, dread)
	ch.Kind, ch.SearchDest = "search_library", "hand"
	return pickOne(t, seat, swamps(5, 40), "precombat_main", ch)
}

func eleshNorn() protocol.CardView {
	return creature(cardID(20), 0, "Elesh Norn, Grand Cenobite", 4, 7, withCost("{5}{W}{W}"), withAbilities("vigilance"))
}

func TestTutorTakesTheReanimationSpellForTheTargetInTheGraveyard(t *testing.T) {
	yard := []protocol.CardView{eleshNorn()}
	in := razakethSearch(t, 24, yard, nil)
	checkPick(t, in, heuristic.New(), "take Dread Return")
	checkPick(t, in, withConfig(func(c *heuristic.Config) { c.TutorPricesReanimation = false }), "take Grave Titan")

	// With no creature card in the graveyard the spell returns nothing.
	checkPick(t, razakethSearch(t, 24, nil, nil), heuristic.New(), "take Grave Titan")

	// A reanimation spell already in hand takes Elesh Norn, and a second
	// one has nothing left to return.
	held := []protocol.CardView{sorcery(cardID(21), 0, "Animate Dead", "{1}{B}", reanimateBack)}
	checkPick(t, razakethSearch(t, 24, yard, held), heuristic.New(), "take Grave Titan")
}

// Reanimate costs life equal to its target's mana value, so at 7 life Elesh
// Norn is no target for it.
func TestTutorReanimationSkipsATargetReanimateCannotPayFor(t *testing.T) {
	reanimate := sorcery(cardID(2), 0, "Reanimate", "{B}", &protocol.PurposeView{
		LosesLifeTargetManaValue: true,
		Targets:                  &[]protocol.TargetPurposeView{{Reanimates: true}},
	})
	titan := creature(cardID(1), 0, "Grave Titan", 6, 6, withCost("{4}{B}{B}"), withAbilities("deathtouch"))
	pick := func(life int) aiseat.Input {
		seat := newSeat(0, withLife(life), withGraveyard(eleshNorn()))
		ch := libraryChoice("razaketh", "Razaketh, the Foulblooded — a card, to hand", 1, 1, titan, reanimate)
		ch.Kind, ch.SearchDest = "search_library", "hand"
		return pickOne(t, seat, swamps(5, 40), "precombat_main", ch)
	}
	checkPick(t, pick(30), heuristic.New(), "take Reanimate")
	checkPick(t, pick(7), heuristic.New(), "take Grave Titan")
}

func TestTutorPricesReanimationIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().TutorPricesReanimation {
		t.Error("DefaultConfig: TutorPricesReanimation is off")
	}
	if heuristic.BaselineConfig().TutorPricesReanimation {
		t.Error("BaselineConfig: TutorPricesReanimation is on")
	}
}
