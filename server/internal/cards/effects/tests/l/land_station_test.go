package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const landStationOracle = "7615157b-af2a-41b9-801e-aca56c485ebd"

func TestLandStationIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(landStationOracle)
	if !ok || spec.Name != "Land Station" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Land Station: %+v ok=%v", spec, ok)
	}
}

// Entering reveals a basic land card from the sideboard and puts it into
// the hand: only basic lands are offered, and a pick is required.
func TestLandStationFetchesABasicLandFromOutsideTheGame(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 2,
		effectstest.OutsideCard("Forest", "Basic Land — Forest"),
		effectstest.OutsideCard("Breeding Pool", "Land — Forest Island"),
		effectstest.OutsideCard("Sol Ring", "Artifact"))
	me := g.Seats[0]
	effectstest.CastCatalogSpell(t, g, "Land Station", "Artifact — Spacecraft", landStationOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChooseCardsFor(g, me.ID)
	if c == nil {
		t.Fatalf("no prompt: %+v", g.PendingChoices)
	}
	if got := effectstest.CandidateNames(g, c); !effectstest.EqualNames(got, []string{"Forest"}) {
		t.Errorf("candidates %v, want only Forest", got)
	}
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{effectstest.SideCardID(me, "Forest")}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.OutsideHandHas(me, "Forest") {
		t.Error("the Forest did not come into the hand")
	}
}

// At 10+ charge counters it is a flying artifact creature with +1/+1 for
// each basic land its controller controls; below that it is none of it.
func TestLandStationBodyAtTenCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	station := effectstest.PushCatalogPermanent(g, me.ID, "Land Station", "Artifact — Spacecraft", landStationOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Breeding Pool", "Land — Forest Island", "", false)
	effectstest.PushCatalogPermanent(g, opp.ID, "Forest", "Basic Land — Forest", "", false)
	if effectstest.IsCreatureNow(g, station) {
		t.Fatal("a Spacecraft with no charge counters is a creature")
	}
	effectstest.AddCountersForTest(g, station, game.CounterCharge, 10)
	g.RunStateChecksForTest()
	if !effectstest.IsCreatureNow(g, station) {
		t.Fatal("not a creature at 10 charge counters")
	}
	if p, tt := effectstest.EffectivePTOf(t, g, station); p != 2 || tt != 2 {
		t.Errorf("P/T = %d/%d, want 2/2 (two basic lands of its controller)", p, tt)
	}
	if !effectstest.HasEffectiveKeyword(t, g, station, "flying") {
		t.Error("no flying at 10+")
	}
}
