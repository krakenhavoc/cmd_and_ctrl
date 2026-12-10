package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const parkMapOracle = "4c74ac17-ee30-4131-bc22-3defc8546cb8"

func TestParkMapIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(parkMapOracle)
	if !ok || spec.Name != "Park Map" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Park Map: %+v ok=%v", spec, ok)
	}
}

func parkMapArt(cards []game.Card, id uuid.UUID, illustration string) {
	for i := range cards {
		if cards[i].InstanceID == id {
			cards[i].Printed = &game.PrintedFacts{IllustrationID: illustration}
		}
	}
}

// Only a land whose artwork no permanent you control shares is offered:
// the same Forest art on the battlefield rules a library Forest out, an
// opponent's permanent does not, and a land with unknown art or a
// nonland card is never offered.
func TestParkMapOffersOnlyLandsWithArtNoPermanentOfYoursHas(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mapID := effectstest.PushCatalogPermanent(g, me.ID, "Park Map", "Artifact", parkMapOracle, false)
	mine := effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	theirs := effectstest.PushCatalogPermanent(g, opp.ID, "Island", "Basic Land — Island", "", false)
	parkMapArt(g.Battlefield.Cards, mine, "art-forest-1")
	parkMapArt(g.Battlefield.Cards, theirs, "art-island-1")

	sameArt := effectstest.StapleLibraryCard(me, "Forest", "Basic Land — Forest")
	otherForest := effectstest.StapleLibraryCard(me, "Forest", "Basic Land — Forest")
	islandOfTheirs := effectstest.StapleLibraryCard(me, "Island", "Basic Land — Island")
	unknown := effectstest.StapleLibraryCard(me, "Swamp", "Basic Land — Swamp")
	nonland := effectstest.StapleLibraryCard(me, "Sol Ring", "Artifact")
	parkMapArt(me.Library.Cards, sameArt, "art-forest-1")
	parkMapArt(me.Library.Cards, otherForest, "art-forest-2")
	parkMapArt(me.Library.Cards, islandOfTheirs, "art-island-1")
	parkMapArt(me.Library.Cards, nonland, "art-sol")

	if err := g.ActivateCatalogAbility(me.ID, mapID, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatalf("no search prompt: %+v", g.PendingChoices)
	}
	offered := map[uuid.UUID]bool{}
	for _, id := range c.SearchCards {
		offered[id] = true
	}
	if offered[sameArt] || offered[unknown] || offered[nonland] {
		t.Errorf("offered a land with the same or unknown art, or a nonland: %v", offered)
	}
	if !offered[otherForest] || !offered[islandOfTheirs] {
		t.Errorf("did not offer both lands with new art: %v", offered)
	}
	effectstest.AnswerSearchByID(t, g, me.ID, otherForest)
	if !me.Hand.Contains(otherForest) {
		t.Error("the chosen land did not reach the hand")
	}
	if g.Battlefield.Contains(mapID) {
		t.Error("the Map is sacrificed as a cost")
	}
}
