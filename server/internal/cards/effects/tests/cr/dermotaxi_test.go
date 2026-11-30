package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dermotaxi (#5458, seam linked-exile-copy-vehicle).

const dermotaxiOracle = "b065ef1d-5cba-41f2-a4b4-a6ae479323d3"

// dermotaxiCast casts Dermotaxi for `me` and lets it resolve.
func dermotaxiCast(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	id := effectstest.CastFromHandForTest(t, g, me, "Dermotaxi", "Artifact — Vehicle", "{2}", dermotaxiOracle, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

// dermotaxiEmptyGraveyards clears every graveyard, so the test's own cards
// are the only candidates.
func dermotaxiEmptyGraveyards(g *game.Game) {
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			p.Graveyard.Cards = nil
		}
	})
}

// TestDermotaxiExilesACreatureCardFromAnyGraveyardLinkedToIt: the imprint
// offers the creature cards of every graveyard, exactly one (CR 614.12), and
// the card named is exiled with this object (CR 406.6, 607.2a).
func TestDermotaxiExilesACreatureCardFromAnyGraveyardLinkedToIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	dermotaxiEmptyGraveyards(g)
	var mine, theirs, rock uuid.UUID
	g.WithWriteLock(func() {
		mine = effectstest.DftABInGraveyard(me, "Bear", "Creature — Bear")
		theirs = effectstest.DftABInGraveyard(opp, "Ogre", "Creature — Ogre")
		rock = effectstest.DftABInGraveyard(opp, "Rock", "Artifact")
	})
	taxi := dermotaxiCast(t, g, me)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no prompt for the creature card to exile")
	}
	if !effectstest.HasID(pick.ChooseCards, mine) || !effectstest.HasID(pick.ChooseCards, theirs) || effectstest.HasID(pick.ChooseCards, rock) {
		t.Errorf("offered %v: want both creature cards and not the artifact", pick.ChooseCards)
	}
	if pick.ChooseMin != 1 || pick.ChooseMax != 1 {
		t.Errorf("bounds %d..%d, want exactly one (not a may)", pick.ChooseMin, pick.ChooseMax)
	}
	// Two cards is more than "a creature card".
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{mine, theirs}); err == nil {
		t.Fatal("exiled two cards")
	}
	// The opponent's graveyard is "a graveyard" too.
	effectstest.AnswerChooseCards(t, g, me.ID, theirs)
	if opp.Graveyard.Contains(theirs) || !g.Exile.Contains(theirs) {
		t.Fatal("the opponent's creature card was not exiled")
	}
	if !me.Graveyard.Contains(mine) {
		t.Error("the other creature card left the graveyard")
	}
	c, ok := effectstest.BattlefieldCard(g, taxi)
	if !ok {
		t.Fatal("Dermotaxi is not on the battlefield")
	}
	var linked []*game.Card
	g.WithWriteLock(func() {
		linked = g.ExiledWithForEffect(game.PermissionCardRef{ID: taxi, Epoch: c.ObjectEpoch})
	})
	if len(linked) != 1 || linked[0].InstanceID != theirs {
		t.Errorf("cards exiled with Dermotaxi: %d, want the Ogre", len(linked))
	}
}

// TestDermotaxiWithNoCreatureCardInAnyGraveyardAsksNothing: nothing to
// exile is nothing to ask, and the ability then does nothing.
func TestDermotaxiWithNoCreatureCardInAnyGraveyardAsksNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	dermotaxiEmptyGraveyards(g)
	g.WithWriteLock(func() { effectstest.DftABInGraveyard(me, "Rock", "Artifact") })
	taxi := dermotaxiCast(t, g, me)
	if effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
		t.Fatal("asked with no creature card in any graveyard")
	}
	var a, b uuid.UUID
	g.WithWriteLock(func() {
		a = effectstest.PushBattlefieldCreature(g, me.ID)
		b = effectstest.PushBattlefieldCreature(g, me.ID)
	})
	if err := g.ActivateCatalogAbility(me.ID, taxi, 0, game.ActivateAbilityParams{TapIDs: []uuid.UUID{a, b}, Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := effectstest.BattlefieldCard(g, taxi)
	if c.Name != "Dermotaxi" || c.IsCreature() {
		t.Errorf("Dermotaxi became %q %q with nothing exiled", c.Name, c.TypeLine)
	}
}

// TestDermotaxiBecomesACopyOfTheExiledCardExceptAVehicleArtifact: tapping two
// untapped creatures makes it a copy of the exiled card until end of turn
// (CR 707.2, 611.2), with Artifact and Vehicle added (CR 707.9b); cleanup puts
// it back.
func TestDermotaxiBecomesACopyOfTheExiledCardExceptAVehicleArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	dermotaxiEmptyGraveyards(g)
	var ogre uuid.UUID
	g.WithWriteLock(func() {
		ogre = effectstest.DftABInGraveyard(me, "Ogre", "Creature — Ogre")
	})
	taxi := dermotaxiCast(t, g, me)
	effectstest.AnswerChooseCards(t, g, me.ID, ogre)
	var a, b uuid.UUID
	g.WithWriteLock(func() {
		a = effectstest.PushBattlefieldCreature(g, me.ID)
		b = effectstest.PushBattlefieldCreature(g, me.ID)
	})
	// One creature is not two.
	if err := g.ActivateCatalogAbility(me.ID, taxi, 0, game.ActivateAbilityParams{TapIDs: []uuid.UUID{a}, Strict: true}); err == nil {
		t.Fatal("activated by tapping one creature")
	}
	if err := g.ActivateCatalogAbility(me.ID, taxi, 0, game.ActivateAbilityParams{TapIDs: []uuid.UUID{a, b}, Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, taxi)
	if !ok {
		t.Fatal("Dermotaxi left the battlefield")
	}
	if c.Name != "Ogre" || !c.IsCreature() || !c.HasSubtype("Ogre") {
		t.Errorf("Dermotaxi is %q %q, want a copy of the Ogre", c.Name, c.TypeLine)
	}
	if !c.HasCardType("artifact") || !c.HasSubtype("Vehicle") {
		t.Errorf("the copy is %q, want it a Vehicle artifact as well", c.TypeLine)
	}
	if p, tough := effectstest.PtOf(t, g, taxi); p != 2 || tough != 2 {
		t.Errorf("the copy is %d/%d, want the Ogre's 2/2", p, tough)
	}
	if !g.Exile.Contains(ogre) {
		t.Error("the exiled card left exile")
	}
	effectstest.DcCleanup(g)
	c, _ = effectstest.BattlefieldCard(g, taxi)
	if c.Name != "Dermotaxi" || c.IsCreature() {
		t.Errorf("after cleanup it is %q %q, want Dermotaxi again", c.Name, c.TypeLine)
	}
}

// TestDermotaxiPickRefusesACardThatLeftItsGraveyard: the pick spans every
// graveyard but is still re-checked live: a card that left its graveyard
// can't be named.
func TestDermotaxiPickRefusesACardThatLeftItsGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	dermotaxiEmptyGraveyards(g)
	var mine, theirs uuid.UUID
	g.WithWriteLock(func() {
		mine = effectstest.DftABInGraveyard(me, "Bear", "Creature — Bear")
		theirs = effectstest.DftABInGraveyard(opp, "Ogre", "Creature — Ogre")
	})
	dermotaxiCast(t, g, me)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no prompt")
	}
	g.WithWriteLock(func() {
		if _, err := opp.Graveyard.Remove(theirs); err != nil {
			t.Fatalf("remove: %v", err)
		}
		opp.Hand.PushTop(game.Card{InstanceID: theirs, Name: "Ogre", TypeLine: "Creature — Ogre", Owner: opp.ID, Controller: opp.ID})
	})
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{theirs}); err == nil {
		t.Fatal("named a card that is in a hand now")
	}
	effectstest.AnswerChooseCards(t, g, me.ID, mine)
	if !g.Exile.Contains(mine) {
		t.Error("the Bear was not exiled")
	}
}
