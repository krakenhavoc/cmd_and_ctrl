package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A trigger that writes something down about "this permanent" (the cards it
// exiled, the modes it chose, the creatures it phased out) names the object it
// triggered from (CR 400.7, CR 607.2a). Every permanent below has changed zones
// before, as one that was cast has.

// triggerSource puts p's permanent onto the battlefield from the hand.
func triggerSource(t *testing.T, g *game.Game, p *game.Player, name, typeLine, oracle string) uuid.UUID {
	t.Helper()
	id := effectstest.B12Push(g, p.ID, name, typeLine, oracle, 3, 3)
	effectstest.BounceAndReturnForTest(t, g, id, p.ID)
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func editPermanent(g *game.Game, id uuid.UUID, f func(c *game.Card)) {
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				f(&g.Battlefield.Cards[i])
			}
		}
	})
}

// "Play a land or cast a spell from among the cards exiled with this
// permanent": the card the upkeep trigger exiled is one, until the Insight has
// left and come back.
func TestHaukensInsightCastsTheCardItsTriggerExiled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	insight := triggerSource(t, g, me, "Hauken's Insight", "Legendary Enchantment", "16d2a56a-7181-4ef3-866b-10dd8615d9e9#1")
	cast := func(id uuid.UUID) error {
		return g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, FromZone: "exile"})
	}
	second := effectstest.TopLibraryCard(me, "Second", "Instant")
	first := effectstest.TopLibraryCard(me, "First", "Instant")
	effectstest.BeginUpkeep(t, g, me.ID)
	effectstest.BeginUpkeep(t, g, me.ID)
	effectstest.AdvanceToMain(t, g)
	if err := cast(first); err != nil {
		t.Fatalf("the exiled card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.BounceAndReturnForTest(t, g, insight, me.ID)
	if err := cast(second); err == nil {
		t.Error("a new Insight cast a card the old one exiled")
	}
}

func TestRogueClassPlaysTheCardItsTriggerExiled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	class := triggerSource(t, g, me, "Rogue Class", "Enchantment — Class", "76f0f39a-ce1b-4935-a6b8-5c4e1a27ab24")
	editPermanent(g, class, func(c *game.Card) { c.ClassLevel = 3 })
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	top := effectstest.TopOfLibrary(opp, "Their Top Card", "Instant", "{U}")
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.FloatForTest(g, me, "R")
	if err := g.CastSpell(me.ID, top, game.CastSpellParams{Strict: true, FromZone: "exile"}); err != nil {
		t.Fatalf("the exiled card at level 3: %v", err)
	}
}

// "From among cards exiled with her": not the cards an earlier Scarlet Witch
// exiled.
func TestScarletWitchOffersOnlyWhatThisObjectExiled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	witch := triggerSource(t, g, me, "Scarlet Witch, Chaotic Avenger", "Legendary Creature — Mutant Warlock Hero", "8c72d54e-97a6-408e-ae77-18d3c96b3bd8")
	hit := func() []uuid.UUID {
		effectstest.TopLibraryCard(me, "Under", "Sorcery")
		effectstest.TopLibraryCard(me, "Over", "Sorcery")
		effectstest.DealCombatDamageToPlayer(g, witch, opp.ID, 3)
		effectstest.PassPriorityUntilChoice(t, g)
		offer := effectstest.LatestChoiceOfKind(g, game.PendingChoiceResolutionCast)
		if offer == nil {
			t.Fatal("no cast was offered")
		}
		return append([]uuid.UUID(nil), offer.DiscardOptions...)
	}
	decline := func() {
		effectstest.DeclineResolutionCast(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
	}
	if n := len(hit()); n != 2 {
		t.Fatalf("%d cards offered, want the two she exiled", n)
	}
	decline()
	if n := len(hit()); n != 4 {
		t.Fatalf("%d cards offered, want the four she has exiled", n)
	}
	decline()
	effectstest.BounceAndReturnForTest(t, g, witch, me.ID)
	if n := len(hit()); n != 2 {
		t.Errorf("%d cards offered, want only the two the new object exiled", n)
	}
}

// "All modes reset and can be chosen again."
func TestYetAnotherNightInVegasResetsItsOwnModes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	triggerSource(t, g, me, "Yet Another Night in Vegas", "Enchantment", "062568d1-e948-4ad7-8132-a2594827c443")
	// "Target creature gets +1/+0" is on offer only with a creature about.
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	upkeep := func() {
		effectstest.AdvanceToStepOf(t, g, (seat+1)%4, game.StepUpkeep)
		effectstest.AdvanceToStepOf(t, g, seat, game.StepUpkeep)
	}
	upkeep()
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1, 2, 3, 4}, 3)
	effectstest.PassPriorityAroundTable(t, g)
	upkeep()
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1, 2, 3, 4}, 4)
}

// "Target creature that hasn't been phased out with this Attraction", for an
// Attraction that was opened from its deck.
func TestFerrisWheelTakesACreatureOnce(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	wheel := effectstest.PushAttraction(g, me.ID, "Ferris Wheel", "9a41a4ad-944f-4326-b53b-1176f98bcce4", 2, 3, 4, 5, 6)
	editPermanent(g, wheel, func(c *game.Card) { c.ObjectEpoch = 1 })
	out := 0
	for i := 0; i < 80; i++ {
		before := g.PhasedOut != nil && g.PhasedOut.Contains(bear)
		effectstest.RollToVisit(t, g, me.ID)
		effectstest.FrSettle(t, g, effectstest.FrCard(bear))
		if now := g.PhasedOut != nil && g.PhasedOut.Contains(bear); now && !before {
			out++
		}
	}
	if out != 1 {
		t.Errorf("phased out %d times with one Attraction, want 1", out)
	}
}
