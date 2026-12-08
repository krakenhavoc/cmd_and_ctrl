package testsp

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 seam S8-39 (owner answer Q21 c): Secret Lair, the plane. "Shiny" is
// a copy its deck entry marked foil, or a Secret Lair printing.

var s839SecretLair = effectstest.PlaneFixture{Oracle: "14fb855f-d1d6-4af3-a8f8-1e7dcb2cc9e5", Name: "Secret Lair", TypeLine: "Plane — Unknown"}

func TestS839SecretLairIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, s839SecretLair)
}

var (
	s839Foil     = &game.PrintedFacts{SetCode: "x", SetName: "Somewhere", Foil: true}
	s839Lair     = &game.PrintedFacts{SetCode: "sld", SetName: "Secret Lair Drop"}
	s839NotShiny = &game.PrintedFacts{SetCode: "x", SetName: "Somewhere"}
)

func s839LibraryCard(p *game.Player, name, typeLine string, printed *game.PrintedFacts) uuid.UUID {
	return effectstest.PushLibraryCard(p, game.Card{Name: name, TypeLine: typeLine, ManaCost: "{1}", Colors: []string{"R"}, Printed: printed})
}

// Planeswalking here, each player searches for a shiny card: a foil card
// and a Secret Lair card are found, a non-shiny card is not offered.
func TestS839SecretLairPlaneswalkSearchesForShinyCards(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s839SecretLair)
	effectstest.AdvanceToMain(t, g)
	foil := s839LibraryCard(g.Seats[0], "Foil Thing", "Artifact", s839Foil)
	lair := s839LibraryCard(g.Seats[1], "Lair Thing", "Artifact", s839Lair)
	plain := s839LibraryCard(g.Seats[2], "Plain Thing", "Artifact", s839NotShiny)
	planeswalkToPlane(t, g, s839SecretLair.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.B07OpenSearchPrompts(g); n != 4 {
		t.Fatalf("%d search prompts, want one per player", n)
	}
	effectstest.AnswerSearchByID(t, g, g.Seats[0].ID, foil)
	effectstest.AnswerSearchByID(t, g, g.Seats[1].ID, lair)
	effectstest.AnswerSearchFailToFind(t, g, g.Seats[2].ID)
	effectstest.AnswerSearchFailToFind(t, g, g.Seats[3].ID)
	if !g.Seats[0].Hand.Contains(foil) || !g.Seats[1].Hand.Contains(lair) {
		t.Error("a shiny card found did not reach its owner's hand")
	}
	if g.Seats[2].Hand.Contains(plain) {
		t.Error("a non-shiny card was put into the hand")
	}
}

// Shiny permanents have protection from non-shiny cards: damage from a
// non-shiny card is prevented, damage from a token (not a card) is not.
// A non-shiny permanent has no protection.
func TestS839SecretLairShinyHaveProtectionFromNonShinyCards(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s839SecretLair)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	push := func(owner uuid.UUID, name string, printed *game.PrintedFacts) uuid.UUID {
		return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear", Power: 2, Toughness: 5,
			Owner: owner, Controller: owner, Printed: printed,
		})
	}
	foil := push(me.ID, "Foil Bear", s839Foil)
	lair := push(me.ID, "Lair Bear", s839Lair)
	plain := push(me.ID, "Plain Bear", s839NotShiny)
	card := push(opp.ID, "Their Card", s839NotShiny)
	token := push(opp.ID, "Their Token", nil)
	for id, want := range map[uuid.UUID]bool{foil: true, lair: true, plain: false} {
		c := effectstest.LayeredCard(t, g, id)
		if got := slices.Contains(c.Effective().Abilities, game.ProtectionFromNonShinyCards); got != want {
			t.Errorf("%s: protection %v, want %v", c.Name, got, want)
		}
	}
	damage := func(src, target uuid.UUID) int {
		before := effectstest.LayeredCard(t, g, target).DamageMarked
		g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(src, target, 1) })
		return effectstest.LayeredCard(t, g, target).DamageMarked - before
	}
	if got := damage(card, foil); got != 0 {
		t.Errorf("a non-shiny card dealt %d damage to a foil creature, want 0", got)
	}
	if got := damage(token, foil); got != 1 {
		t.Errorf("a token dealt %d damage to a foil creature, want 1 (a token is not a card)", got)
	}
	if got := damage(card, plain); got != 1 {
		t.Errorf("a non-shiny card dealt %d damage to a non-shiny creature, want 1", got)
	}
	if got := damage(lair, foil); got != 1 {
		t.Errorf("a shiny card dealt %d damage to a foil creature, want 1", got)
	}
}

// Chaos: reveal until a shiny nonland card (a shiny land and a non-shiny
// spell are passed over); declined, it goes to the hand and the others to
// the bottom.
func TestS839SecretLairChaosRevealsUntilAShinyNonlandCard(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, s839SecretLair)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	hit := s839LibraryCard(me, "Foil Bolt", "Instant", s839Foil)
	land := s839LibraryCard(me, "Foil Land", "Land", s839Foil)
	spell := s839LibraryCard(me, "Plain Spell", "Sorcery", s839NotShiny)
	g.WithWriteLock(func() { g.ChaosEnsuesForEffect(me.ID, plane.InstanceID) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DeclineResolutionCast(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(hit) {
		t.Fatal("the declined shiny card is not in the hand")
	}
	lib := me.Library.Cards
	if len(lib) < 2 {
		t.Fatal("library too small")
	}
	bottom := []uuid.UUID{lib[0].InstanceID, lib[1].InstanceID}
	if !slices.Contains(bottom, land) || !slices.Contains(bottom, spell) {
		t.Errorf("the other revealed cards are not on the bottom: %v", bottom)
	}
}
