package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_seam8_09_zone_grants_test.go — the planes of S82 seam S8-09
// (#6479): Grixis, Bicycle Rack and Terminus, End of the Line.

var (
	s809Grixis   = effectstest.PlaneFixture{Oracle: "1aaa60e4-47a8-4255-8a09-5f00922ccf6d", Name: "Grixis", TypeLine: "Plane — Alara"}
	s809Bicycle  = effectstest.PlaneFixture{Oracle: "9580cf0a-0c0d-4e78-a6cc-bb14c5cc5d23", Name: "Bicycle Rack", TypeLine: "Plane — Amsterdam"}
	s809Terminus = effectstest.PlaneFixture{Oracle: "3d6eaa1e-8119-4576-a785-55216d9d127e", Name: "Terminus, End of the Line", TypeLine: "Plane — Atlanta"}
)

const (
	s809GrixisUnearthRef  = "grant:grixis/unearth:0:0"
	s809BicycleCyclingRef = "grant:bicycle-rack/cycling:0:0"
)

func TestS809PlanesAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, s809Grixis, s809Bicycle, s809Terminus)
}

func s809DeadCreature(p *game.Player, name, cost string) uuid.UUID {
	id := uuid.New()
	p.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Zombie", ManaCost: cost, Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID})
	return id
}

func TestS809GrixisGivesBlueBlackRedCreatureCardsUnearthAtTheirManaCost(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s809Grixis)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	var blue, green, theirs uuid.UUID
	g.WithWriteLock(func() {
		blue = s809DeadCreature(me, "Drowned Knight", "{2}{U}")
		green = s809DeadCreature(me, "Dead Bear", "{1}{G}")
		theirs = s809DeadCreature(opp, "Their Ghoul", "{B}")
	})
	g.BumpLayerVersionForTest()

	effectstest.FloatMana(t, g, me, "{U}{C}")
	if err := g.ActivateCatalogAbility(me.ID, blue, 0, game.ActivateAbilityParams{Strict: true, Ref: s809GrixisUnearthRef}); err == nil {
		t.Fatal("unearthed for less than the card's mana cost {2}{U}")
	}
	if err := g.ActivateCatalogAbility(me.ID, green, 0, game.ActivateAbilityParams{Strict: true, Ref: s809GrixisUnearthRef}); err == nil {
		t.Fatal("a green creature card has unearth")
	}
	if err := g.ActivateCatalogAbility(opp.ID, theirs, 0, game.ActivateAbilityParams{Strict: true, Ref: s809GrixisUnearthRef}); err == nil {
		t.Fatal("a player who is not the planar controller has unearth from the plane")
	}
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, blue, 0, game.ActivateAbilityParams{Strict: true, Ref: s809GrixisUnearthRef}); err != nil {
		t.Fatalf("unearth for the card's mana cost: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(blue) {
		t.Fatal("the unearthed card is not on the battlefield")
	}
	effectstest.AssertKeywords(t, g, blue, "haste")
}

func TestS809GrixisChaosReanimatesACreatureCardFromAnyGraveyard(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, s809Grixis)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	var theirs uuid.UUID
	g.WithWriteLock(func() { theirs = s809DeadCreature(opp, "Their Bear", "{1}{G}") })
	sorcery := effectstest.PushGraveyardCardWithTypeLineID(opp, "Their Ritual", "Sorcery")
	rollChaos(t, g, me.ID)
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n == 0 {
		effectstest.PassPriorityAroundTable(t, g)
	}
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(sorcery)); err == nil {
		t.Fatal("a noncreature card was accepted as the target")
	}
	effectstest.AnswerPickTarget(t, g, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(theirs) {
		t.Fatal("the targeted creature card did not enter")
	}
	if c := effectstest.BattlefieldCardPtr(t, g, theirs); c.Controller != me.ID || c.Owner != opp.ID {
		t.Errorf("controller %v owner %v, want the planar controller to control the opponent's card", c.Controller, c.Owner)
	}
}

func TestS809BicycleRackGivesEveryPlayersHandCyclingTwo(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s809Bicycle)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.PushHandCardWithManaCost(me, "My Ogre", "Creature — Ogre", "{2}{R}")
	theirs := effectstest.PushHandCardWithManaCost(opp, "Their Ogre", "Creature — Ogre", "{2}{R}")
	g.BumpLayerVersionForTest()

	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, mine, 0, game.ActivateAbilityParams{Strict: true, Ref: s809BicycleCyclingRef}); err == nil {
		t.Fatal("cycled for {1}")
	}
	effectstest.FloatMana(t, g, me, "{C}")
	hand := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, mine, 0, game.ActivateAbilityParams{Strict: true, Ref: s809BicycleCyclingRef}); err != nil {
		t.Fatalf("the planar controller cycles: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(mine) || me.Hand.Size() != hand {
		t.Errorf("cycling: card in graveyard %v, hand %d → %d (want discard one, draw one)", me.Graveyard.Contains(mine), hand, me.Hand.Size())
	}

	// Another player's hand has it too, and that player cycles their own card.
	g.WithWriteLock(func() { g.Turn.PriorityHolder = opp.Seat })
	effectstest.FloatMana(t, g, opp, "{C}{C}")
	if err := g.ActivateCatalogAbility(opp.ID, theirs, 0, game.ActivateAbilityParams{Strict: true, Ref: s809BicycleCyclingRef}); err != nil {
		t.Fatalf("another player cycles their own card: %v", err)
	}
	if !opp.Graveyard.Contains(theirs) {
		t.Error("the opponent's cycled card was not discarded")
	}
}

func TestS809BicycleRackChaosPumpsYourCreaturesByYourDiscards(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s809Bicycle)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirBear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := effectstest.EffectivePTOf(t, g, bear); p != 2 || tt != 2 {
		t.Fatalf("with no discards the Bear is %d/%d, want 2/2", p, tt)
	}
	// Cycle two cards: each is a discard (CR 702.29a).
	for i := 0; i < 2; i++ {
		c := effectstest.PushHandCardWithManaCost(me, "Fodder", "Sorcery", "{1}")
		g.BumpLayerVersionForTest()
		effectstest.FloatMana(t, g, me, "{C}{C}")
		if err := g.ActivateCatalogAbility(me.ID, c, 0, game.ActivateAbilityParams{Strict: true, Ref: s809BicycleCyclingRef}); err != nil {
			t.Fatalf("cycle %d: %v", i, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if p, tt := effectstest.EffectivePTOf(t, g, bear); p != 4 || tt != 4 {
		t.Errorf("after two discards the Bear is %d/%d, want 4/4", p, tt)
	}
	if p, tt := effectstest.EffectivePTOf(t, g, theirBear); p != 2 || tt != 2 {
		t.Errorf("the opponent's creature is %d/%d, want 2/2 (only yours gain it)", p, tt)
	}
}

func TestS809TerminusGivesYourHandMiracleAtManaCostMinusFour(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s809Terminus)
	effectstest.AdvanceToMain(t, g)
	seat := (g.Turn.ActiveSeat + 1) % len(g.Seats)
	me := g.Seats[seat]
	spell := effectstest.DrawMiracleInOwnDrawStep(t, g, seat, "Big Sorcery", "Sorcery", "{5}{U}", "")
	if up, _ := effectstest.FaceUpPlane(g, s809Terminus.Oracle); up.Controller != me.ID {
		t.Fatalf("the planar controller is %v, want the active player %v", up.Controller, me.ID)
	}
	effectstest.RevealAndResolve(t, g, me)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{U}"); err != nil {
		t.Fatal(err)
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AlternativeCost: game.AltCostKeyGrantedMiracle}); err == nil {
		t.Fatal("{U} paid the miracle cost {1}{U}")
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}"); err != nil {
		t.Fatal(err)
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AlternativeCost: game.AltCostKeyGrantedMiracle}); err != nil {
		t.Fatalf("the miracle cast for {1}{U}: %v", err)
	}
}

func TestS809TerminusOffersNothingForALandOrOnceThePlaneIsGone(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s809Terminus)
	effectstest.AdvanceToMain(t, g)
	seat := (g.Turn.ActiveSeat + 1) % len(g.Seats)
	me := g.Seats[seat]
	effectstest.DrawMiracleInOwnDrawStep(t, g, seat, "Island", "Basic Land — Island", "", "")
	if effectstest.MiraclePrompt(g, me.ID) != nil {
		t.Error("a land card was offered miracle")
	}

	g2, _ := effectstest.NewPlaneGame(t, s809Terminus)
	effectstest.AdvanceToMain(t, g2)
	walker := g2.Seats[g2.Turn.ActiveSeat]
	g2.WithWriteLock(func() { _ = g2.PlaneswalkForEffect(walker.ID) })
	effectstest.PassPriorityAroundTable(t, g2)
	seat2 := (g2.Turn.ActiveSeat + 1) % len(g2.Seats)
	effectstest.DrawMiracleInOwnDrawStep(t, g2, seat2, "Big Sorcery", "Sorcery", "{5}{U}", "")
	if effectstest.MiraclePrompt(g2, g2.Seats[seat2].ID) != nil {
		t.Error("a plane planeswalked away from still offered miracle")
	}
}

func TestS809TerminusPlaneswalkPutsEveryCreatureOnTheBottom(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s809Terminus)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	a := effectstest.B12Creature(g, me.ID, "Mine A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Mine B", "Creature — Bear", 2, 2)
	c := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	rock := effectstest.PushCatalogPermanent(g, me.ID, "Rock", "Artifact", "", false)
	planeswalkToPlane(t, g, s809Terminus.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b, c} {
		if g.Battlefield.Contains(id) {
			t.Errorf("creature %v is still on the battlefield", id)
		}
	}
	if !g.Battlefield.Contains(rock) {
		t.Error("a noncreature permanent left")
	}
	if !effectstest.SameSet(effectstest.LibraryBottom(me, 2), []uuid.UUID{a, b}) {
		t.Error("your creatures are not the bottom two cards of your library")
	}
	if !effectstest.SameSet(effectstest.LibraryBottom(opp, 1), []uuid.UUID{c}) {
		t.Error("the opponent's creature is not on the bottom of their library")
	}
}
