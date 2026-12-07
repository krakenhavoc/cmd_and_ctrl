package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_11_cards_test.go — S82 GAP9 seam S9-11 (#6479), batch h020: the
// cards S8-25 left, cast or played as though they were another card
// (game/cast_as.go), with the catalog pool installed as the server installs
// the real one.

const (
	s911Dreadmaw     = "549443ab-620e-433a-b782-386cb23b0052"
	s911DreadmawCard = "08c7db90-c0cf-4482-b7ee-bb033e5996d2"
)

func TestS911CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		s911Dreadmaw: "The Colossal Dreadmaw",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

// --- The Colossal Dreadmaw ----------------------------------------------------

func s911DreadmawPool(t *testing.T) {
	t.Helper()
	dread := s803Card(s911DreadmawCard, "Colossal Dreadmaw", "Creature — Dinosaur", "{4}{G}{G}", 6, 6)
	dread.Keywords = []string{"trample"}
	s803Install(t, dread, s803Card(s825Bears, "Grizzly Bears", "Creature — Bear", "{1}{G}", 2, 2))
}

func TestS911TheColossalDreadmawCastsACreatureCardAsColossalDreadmaw(t *testing.T) {
	s911DreadmawPool(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "The Colossal Dreadmaw", "Legendary Creature — Dinosaur", s911Dreadmaw, 6, 6)
	ogre := s825Hand(g, me, "Hill Giant", "Creature — Giant", "{3}{R}", "R")
	shock := s825Hand(g, me, "Shock", "Instant", "{R}", "R")
	effectstest.AdvanceToMain(t, g)
	if err := g.PerformSpecialAction(me.ID, shock, game.SpecialActionCastAs, game.SpecialActionParams{}); err == nil {
		t.Error("a noncreature card was declared as Colossal Dreadmaw")
	}
	if err := g.PerformSpecialAction(me.ID, ogre, game.SpecialActionCastAs, game.SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	// It costs Colossal Dreadmaw's {4}{G}{G} now: the Hill Giant's {3}{R}
	// no longer pays for it.
	effectstest.B06AddMana(me, "R", "C", "C", "C")
	if err := g.CastSpell(me.ID, ogre, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("cast as Colossal Dreadmaw for the Hill Giant's {3}{R}")
	}
	if c, _ := s825Where(g, ogre); c.Name != "Colossal Dreadmaw" || c.ManaCost != "{4}{G}{G}" {
		t.Fatalf("declared card is %q %s, want Colossal Dreadmaw {4}{G}{G}", c.Name, c.ManaCost)
	}
	effectstest.B06AddMana(me, "G", "G", "C")
	if err := g.CastSpell(me.ID, ogre, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast as Colossal Dreadmaw: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, zone := s825Where(g, ogre)
	if zone != game.ZoneBattlefield || c.Name != "Colossal Dreadmaw" || c.Power != 6 || c.Toughness != 6 {
		t.Fatalf("resolved as %q %d/%d in %s, want a 6/6 Colossal Dreadmaw on the battlefield", c.Name, c.Power, c.Toughness, zone)
	}
	if !effectstest.HasEffectiveKeyword(t, g, ogre, "trample") {
		t.Error("the Colossal Dreadmaw it became has no trample")
	}
}

func TestS911TheColossalDreadmawReachesOnlyItsControllersHand(t *testing.T) {
	s911DreadmawPool(t)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "The Colossal Dreadmaw", "Legendary Creature — Dinosaur", s911Dreadmaw, 6, 6)
	theirs := s825Hand(g, opp, "Hill Giant", "Creature — Giant", "{3}{R}", "R")
	effectstest.AdvanceToMain(t, g)
	if err := g.PerformSpecialAction(opp.ID, theirs, game.SpecialActionCastAs, game.SpecialActionParams{}); err == nil {
		t.Error("an opponent declared a card as Colossal Dreadmaw under my permission")
	}
}

// --- Imaginary Friends (Plane) ------------------------------------------------

const (
	s911Imaginary  = "ae9aa9e8-a522-4a9a-9acf-0b1c6d48e8e8"
	s911BannedBear = "banned-bear-test"
	s911GreenSorc  = "green-sorcery-test"
)

var s911ImaginaryPlane = effectstest.PlaneFixture{Oracle: s911Imaginary, Name: "Imaginary Friends (Plane)", TypeLine: "Plane — Secret Lair"}

// s911LegalPool is a catalog pool whose facts carry Commander legality, as
// the server's pool does (deck.Collection): every card but the banned one.
type s911LegalPool struct{ cards []game.Card }

func (p s911LegalPool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		f := game.FactsOfCatalogCard(c)
		if c.OracleID != s911BannedBear {
			f.Legal = []string{"commander", "legacy"}
		}
		out = append(out, f)
	}
	return out
}

func (p s911LegalPool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func s911ImaginaryPool(t *testing.T) {
	t.Helper()
	prev := game.CatalogCardPool
	game.CatalogCardPool = s911LegalPool{cards: []game.Card{
		s803Card(s825Bears, "Grizzly Bears", "Creature — Bear", "{1}{G}", 2, 2),
		s803Card(s911BannedBear, "Banned Bear", "Creature — Bear", "{1}{G}", 5, 5),
		s803Card(s911GreenSorc, "Green Sorcery", "Sorcery", "{1}{G}", 0, 0),
		s803Card(s825Runeclaw, "Runeclaw Bear", "Creature — Bear", "{G}{1}", 2, 2),
		s803Card("red-bear-test", "Red Bear", "Creature — Bear", "{1}{R}", 2, 2),
	}}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

func TestS911ImaginaryFriendsCastsASpellAsALegalCardWithTheSameTypeAndCost(t *testing.T) {
	s911ImaginaryPool(t)
	g, _ := effectstest.NewPlaneGame(t, s911ImaginaryPlane)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	elf := s825Hand(g, me, "Some Elf", "Creature — Elf", "{1}{G}", "G")
	if err := g.PerformSpecialAction(me.ID, elf, game.SpecialActionCastAsChosen, game.SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	// Same card types and an identical mana cost, colour included
	// (CR 202.1), legal in Commander: not the banned card, the sorcery,
	// or the red card.
	if vocab := s825Choose(t, g, me.ID, "Grizzly Bears"); !slices.Equal(vocab, []string{"Grizzly Bears", "Runeclaw Bear"}) {
		t.Errorf("vocabulary %v, want Grizzly Bears and Runeclaw Bear", vocab)
	}
	effectstest.B06AddMana(me, "G", "C")
	if err := g.CastSpell(me.ID, elf, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, zone := s825Where(g, elf); zone != game.ZoneBattlefield || c.Name != "Grizzly Bears" {
		t.Fatalf("resolved as %q in %s, want Grizzly Bears on the battlefield", c.Name, zone)
	}
}

func TestS911ImaginaryFriendsDoesNotReachALandOrAnUnmatchedCard(t *testing.T) {
	s911ImaginaryPool(t)
	g, _ := effectstest.NewPlaneGame(t, s911ImaginaryPlane)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	swamp := s825Hand(g, me, "Swamp", "Basic Land — Swamp", "")
	odd := s825Hand(g, me, "Odd Artifact", "Artifact", "{7}")
	if err := g.PerformSpecialAction(me.ID, swamp, game.SpecialActionCastAsChosen, game.SpecialActionParams{}); err == nil {
		t.Error("a land was declared as another card (\"cast spells\")")
	}
	if err := g.PerformSpecialAction(me.ID, odd, game.SpecialActionCastAsChosen, game.SpecialActionParams{}); err == nil {
		t.Error("a card no catalog card matches was declared")
	}
}

// s911Chaos makes chaos ensue for the active player and passes until the
// chaos ability has resolved as far as its first prompt.
func s911Chaos(t *testing.T, g *game.Game) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: me.ID, Sides: 6, PlanarFace: game.PlanarFaceChaos})
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
}

func s911ChaosLibrary(g *game.Game, me *game.Player) (land1, land2, elf uuid.UUID) {
	g.WithWriteLock(func() {
		effectstest.PushLibraryTyped(me, "Deep Card", "Sorcery")
		elf = uuid.New()
		me.Library.PushTop(game.Card{InstanceID: elf, Name: "Some Elf", TypeLine: "Creature — Elf", ManaCost: "{1}{G}",
			Colors: []string{"G"}, Power: 1, Toughness: 1, PrintedPTKnown: true, Owner: me.ID, Controller: me.ID})
		land1 = effectstest.PushLibraryTyped(me, "Forest", "Basic Land — Forest")
		land2 = effectstest.PushLibraryTyped(me, "Island", "Basic Land — Island")
	})
	return land1, land2, elf
}

func TestS911ImaginaryFriendsChaosCastsTheCardFreeOnlyAsAnotherCard(t *testing.T) {
	s911ImaginaryPool(t)
	g, _ := effectstest.NewPlaneGame(t, s911ImaginaryPlane)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	land1, land2, elf := s911ChaosLibrary(g, me)
	s911Chaos(t, g)
	// The rest are on the bottom already; the nonland card waits in exile.
	if _, zone := s825Where(g, elf); zone != game.ZoneExile {
		t.Fatalf("the nonland card is in %s, want exile", zone)
	}
	for _, id := range []uuid.UUID{land1, land2} {
		if _, zone := s825Where(g, id); zone != game.ZoneLibrary {
			t.Errorf("an exiled land is in %s, want the library's bottom", zone)
		}
	}
	if b := me.Library.Cards[0].InstanceID; b != land1 && b != land2 {
		t.Error("the library's bottom card is not one of the exiled lands")
	}
	// The card it may be cast as is asked first.
	if vocab := s825Choose(t, g, me.ID, "Runeclaw Bear"); !slices.Equal(vocab, []string{"Grizzly Bears", "Runeclaw Bear"}) {
		t.Errorf("vocabulary %v", vocab)
	}
	if c, _ := s825Where(g, elf); c.Name != "Runeclaw Bear" {
		t.Fatalf("offered as %q, want Runeclaw Bear", c.Name)
	}
	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, elf)
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, elf, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("free cast as Runeclaw Bear: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, zone := s825Where(g, elf); zone != game.ZoneBattlefield || c.Name != "Runeclaw Bear" {
		t.Fatalf("resolved as %q in %s, want Runeclaw Bear on the battlefield", c.Name, zone)
	}
}

func TestS911ImaginaryFriendsChaosDeclinedLeavesTheCardInExileAsItself(t *testing.T) {
	s911ImaginaryPool(t)
	g, _ := effectstest.NewPlaneGame(t, s911ImaginaryPlane)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	_, _, elf := s911ChaosLibrary(g, me)
	s911Chaos(t, g)
	s825Choose(t, g, me.ID, "Grizzly Bears")
	effectstest.DeclineResolutionCasts(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	c, zone := s825Where(g, elf)
	if zone != game.ZoneExile || c.Name != "Some Elf" || c.CastAs != nil {
		t.Fatalf("the declined card is %q in %s (cast-as %v), want its own Some Elf in exile", c.Name, zone, c.CastAs)
	}
	if err := g.CastSpell(me.ID, elf, game.CastSpellParams{Strict: true, FromZone: string(game.ZoneExile)}); err == nil {
		t.Error("the declined card was cast from exile afterwards")
	}
}

func TestS911ImaginaryFriendsChaosOffersNothingForACardNoCardMatches(t *testing.T) {
	s911ImaginaryPool(t)
	g, _ := effectstest.NewPlaneGame(t, s911ImaginaryPlane)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	odd := uuid.New()
	g.WithWriteLock(func() {
		me.Library.PushTop(game.Card{InstanceID: odd, Name: "Odd Artifact", TypeLine: "Artifact", ManaCost: "{7}", Owner: me.ID, Controller: me.ID})
	})
	s911Chaos(t, g)
	if s803NamePrompt(g, me.ID) != nil || effectstest.ResolutionCastOfferFor(g, me.ID) != nil {
		t.Fatal("a card no catalog card matches was offered: it may be cast only as another card")
	}
	if c, zone := s825Where(g, odd); zone != game.ZoneExile || c.Name != "Odd Artifact" {
		t.Errorf("the card is %q in %s, want it in exile as itself", c.Name, zone)
	}
}
