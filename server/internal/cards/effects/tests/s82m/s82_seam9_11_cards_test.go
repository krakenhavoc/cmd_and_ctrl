package testss82m

import (
	"testing"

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
