package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// seam8_09_library_top_self_test.go — a card's own "As long as this card is
// the top card of your library, you may look at it any time and you may
// cast it" (S82 seam S8-09, #6479): Chittering Illuminator and Pearl Lake
// Warden // Nesting Instinct.

const (
	s809ChitteringOracle = "4b824a46-8f23-47ac-b9c5-18a884162a41"
	s809PearlLakeOracle  = "d0d231f1-03b1-4896-9cee-2aa77e6f8a1e"
)

func s809TopVisibleTo(g *game.Game, owner, viewer uuid.UUID) bool {
	var v bool
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked(); v = g.LibraryTopVisibleToLocked(owner, viewer) })
	return v
}

func s809PushLibrary(p *game.Player, c game.Card) uuid.UUID {
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	p.Library.PushTop(c)
	return c.InstanceID
}

func TestS809ChitteringIlluminatorCastsItselfFromTheTopOfYourLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMain(t, g)
	chit := s809PushLibrary(me, game.Card{Name: "Chittering Illuminator", OracleID: s809ChitteringOracle,
		TypeLine: "Enchantment Creature — Squirrel Glimmer", ManaCost: "{G}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2})
	if !s809TopVisibleTo(g, me.ID, me.ID) {
		t.Error("its owner may look at it on top of their library")
	}
	if s809TopVisibleTo(g, me.ID, opp.ID) {
		t.Error("an opponent sees it too")
	}
	effectstest.FloatMana(t, g, me, "{G}")
	if err := g.CastSpell(me.ID, chit, game.CastSpellParams{FromZone: "library", Strict: true}); err == nil {
		t.Fatal("cast for less than {G}{G}")
	}
	effectstest.FloatMana(t, g, me, "{G}")
	if err := g.CastSpell(me.ID, chit, game.CastSpellParams{FromZone: "library", Strict: true}); err != nil {
		t.Fatalf("cast it from the top of the library: %v", err)
	}
	effectstest.B21SettleStack(t, g)
	if !g.Battlefield.Contains(chit) {
		t.Fatal("it did not resolve")
	}

	// On the battlefield: a creature card on top may be looked at and cast;
	// a noncreature card may not.
	sorc := s809PushLibrary(me, game.Card{Name: "Some Sorcery", TypeLine: "Sorcery", ManaCost: "{G}"})
	if s809TopVisibleTo(g, me.ID, me.ID) {
		t.Error("a sorcery on top is visible")
	}
	effectstest.FloatMana(t, g, me, "{G}")
	if err := g.CastSpell(me.ID, sorc, game.CastSpellParams{FromZone: "library", Strict: true}); err == nil {
		t.Error("a sorcery was cast from the top of the library")
	}
	g.WithWriteLock(func() { me.ManaPool = nil })
	bear := s809PushLibrary(me, game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2})
	if !s809TopVisibleTo(g, me.ID, me.ID) {
		t.Error("a creature card on top is not visible to its owner")
	}
	effectstest.FloatMana(t, g, me, "{C}{G}")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{FromZone: "library", Strict: true}); err != nil {
		t.Fatalf("cast a creature card from the top: %v", err)
	}
}

func TestS809ChitteringIlluminatorBelowTheTopIsNotCastable(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	chit := s809PushLibrary(me, game.Card{Name: "Chittering Illuminator", OracleID: s809ChitteringOracle,
		TypeLine: "Enchantment Creature — Squirrel Glimmer", ManaCost: "{G}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2})
	s809PushLibrary(me, game.Card{Name: "Some Sorcery", TypeLine: "Sorcery", ManaCost: "{G}"})
	if s809TopVisibleTo(g, me.ID, me.ID) {
		t.Error("the top card is visible though Chittering Illuminator is not on top")
	}
	effectstest.FloatMana(t, g, me, "{G}{G}")
	if err := g.CastSpell(me.ID, chit, game.CastSpellParams{FromZone: "library", Strict: true}); err == nil {
		t.Error("cast from below the top of the library")
	}
}

func TestS809PearlLakeWardenCastsEitherHalfFromTheTop(t *testing.T) {
	for _, face := range []int{0, 1} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.ToMain(t, g)
		s809PushLibrary(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
		warden := s809PushLibrary(me, s809PearlLakeCard())
		if !s809TopVisibleTo(g, me.ID, me.ID) || s809TopVisibleTo(g, me.ID, opp.ID) {
			t.Fatal("its owner, and only its owner, may look at it on top")
		}
		if face == 0 {
			effectstest.FloatMana(t, g, me, "{C}{C}{C}{U}")
		} else {
			effectstest.FloatMana(t, g, me, "{C}{C}{G}")
		}
		if err := g.CastSpell(me.ID, warden, game.CastSpellParams{FromZone: "library", Strict: true, Face: face}); err != nil {
			t.Fatalf("cast face %d from the top: %v", face, err)
		}
		effectstest.B21SettleStack(t, g)
		if face == 0 && !g.Battlefield.Contains(warden) {
			t.Error("the Dragon did not enter")
		}
		if face == 1 && effectstest.CountOnBattlefield(g, "Forest", me.ID) != 1 {
			t.Error("Nesting Instinct did not put the land onto the battlefield")
		}
	}
}

// s809PearlLakeCard is the omen card as deck.toGameCard builds it: layout
// adventure, the Dragon as face 0 and the Omen as face 1.
func s809PearlLakeCard() game.Card {
	c := game.Card{
		OracleID: s809PearlLakeOracle,
		Layout:   game.LayoutAdventure,
		Faces: []game.Face{
			{Name: "Pearl Lake Warden", TypeLine: "Creature — Dragon", ManaCost: "{3}{U}", Colors: []string{"U"}, Power: 4, Toughness: 5},
			{Name: "Nesting Instinct", TypeLine: "Sorcery — Omen", ManaCost: "{2}{G}", Colors: []string{"G"}},
		},
	}
	c.SetFace(0)
	return c
}
