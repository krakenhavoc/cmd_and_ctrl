package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_seam8_09_windriddle_test.go — Windriddle Palaces (S82 seam S8-09,
// #6479).

var s809Windriddle = effectstest.PlaneFixture{Oracle: "e4b941d1-60cb-4e14-89a4-62a9785f6eda", Name: "Windriddle Palaces", TypeLine: "Plane — Belenon"}

func TestS809WindriddlePalacesIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, s809Windriddle)
}

func s809LibraryTop(p *game.Player, c game.Card) uuid.UUID {
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	p.Library.PushTop(c)
	return c.InstanceID
}

func s809Sees(g *game.Game, owner, viewer uuid.UUID) bool {
	var v bool
	g.WithWriteLock(func() { v = g.LibraryTopVisibleToLocked(owner, viewer) })
	return v
}

func TestS809WindriddlePalacesPlaysFromTheTopOfAnyLibrary(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s809Windriddle)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	if !s809Sees(g, opp.ID, me.ID) || !s809Sees(g, me.ID, opp.ID) || !s809Sees(g, opp.ID, opp.ID) {
		t.Error("every library's top card is revealed to every player")
	}
	bear := s809LibraryTop(opp, game.Card{Name: "Their Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2})
	effectstest.FloatMana(t, g, me, "{C}{G}")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{FromZone: "library", Strict: true}); err != nil {
		t.Fatalf("cast the top of another player's library: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Fatal("the spell did not resolve")
	}
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == bear && c.Controller != me.ID {
			t.Error("the caster does not control the permanent")
		}
	}
	forest := s809LibraryTop(opp, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	if err := g.CastSpell(me.ID, forest, game.CastSpellParams{FromZone: "library", Strict: true}); err != nil {
		t.Fatalf("play a land from the top of another player's library: %v", err)
	}
	if !g.Battlefield.Contains(forest) {
		t.Error("the land was not played")
	}

	// Below the top is not reachable.
	under := s809LibraryTop(opp, game.Card{Name: "Under", TypeLine: "Artifact", ManaCost: "{0}"})
	s809LibraryTop(opp, game.Card{Name: "Over", TypeLine: "Artifact", ManaCost: "{0}"})
	if err := g.CastSpell(me.ID, under, game.CastSpellParams{FromZone: "library", Strict: true}); err == nil {
		t.Error("cast a card below the top of a library")
	}
}

func TestS809WindriddlePalacesChaosMillsEachPlayer(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s809Windriddle)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	before := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		before[p.ID] = p.Graveyard.Size()
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if got := p.Graveyard.Size() - before[p.ID]; got != 1 {
			t.Errorf("seat %d milled %d, want 1", p.Seat, got)
		}
	}
}
