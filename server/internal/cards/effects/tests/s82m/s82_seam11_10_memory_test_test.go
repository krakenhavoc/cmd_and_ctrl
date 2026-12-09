package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam11_10_memory_test_test.go — Memory Test (S82 GAP11 seam S11-10,
// #6479): exiled cards turned face down afterwards, linked to the
// Attraction, and a chain of card-name prompts judged against them.

const s1110MemoryTestOracle = "4f37171c-a435-4de0-86c8-3d721d276816"

func TestS1110MemoryTestIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, s1110MemoryTestOracle, "Memory Test")
}

// s1110MemoryTestEnters seeds the opponent's library (bottom first) and
// moves Memory Test onto the battlefield, aiming its enters ability at the
// opponent. It returns the Attraction and the nonland cards, bottom first.
func s1110MemoryTestEnters(t *testing.T) (g *game.Game, me, opp *game.Player, attraction uuid.UUID, nonland, lands []uuid.UUID, top uuid.UUID) {
	t.Helper()
	g = effectstest.InMainPhase(t)
	me, opp = g.Seats[0], g.Seats[1]
	opp.Library.Cards = nil
	names := []string{"Spell A", "Land A", "Spell B", "Spell C", "Land B", "Spell D", "Spell E", "Spell F"}
	for _, n := range names {
		typ := "Sorcery"
		if n[:4] == "Land" {
			typ = "Land"
		}
		c := game.Card{InstanceID: uuid.New(), Name: n, TypeLine: typ, Owner: opp.ID, Controller: opp.ID}
		opp.Library.PushBottom(c)
		switch {
		case n == "Spell F":
			top = c.InstanceID
		case typ == "Land":
			lands = append(lands, c.InstanceID)
		default:
			nonland = append(nonland, c.InstanceID)
		}
	}
	// PushBottom put "Spell F" at the very bottom; move it to the top so the
	// bottom run is Spell E, Spell D, Land B, Spell C, Spell B, Land A, Spell A.
	g.WithWriteLock(func() {
		c, _ := opp.Library.Remove(top)
		opp.Library.PushTop(c)
	})
	at := effectstest.AttractionCard(me.ID, "Memory Test", s1110MemoryTestOracle, 1, 2, 3, 4, 5, 6)
	me.Hand.PushTop(at)
	attraction = at.InstanceID
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, attraction); err != nil {
		t.Fatalf("enter Memory Test: %v", err)
	}
	effectstest.AnswerPickTargetPlayerIfOpen(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, opp, attraction, nonland, lands, top
}

func s1110Exiled(g *game.Game, id uuid.UUID) (game.Card, bool) {
	var out game.Card
	ok := false
	g.ReadSnapshot(func() {
		for _, c := range g.Exile.Cards {
			if c.InstanceID == id {
				out, ok = c, true
			}
		}
	})
	return out, ok
}

func TestS1110MemoryTestExilesFromTheBottomUntilFiveNonlandFaceDown(t *testing.T) {
	g, me, opp, _, nonland, lands, top := s1110MemoryTestEnters(t)
	for _, id := range nonland {
		c, ok := s1110Exiled(g, id)
		if !ok {
			t.Fatalf("nonland card %v was not exiled", id)
		}
		if !c.FaceDown || c.KnownBy[me.ID] || c.KnownBy[opp.ID] {
			t.Errorf("%s: face down %v, knowers %v — want face down and unknown", c.Name, c.FaceDown, c.KnownBy)
		}
	}
	for _, id := range lands {
		c, ok := s1110Exiled(g, id)
		if !ok || c.FaceDown {
			t.Errorf("a land passed on the way was not exiled face up: %+v", c)
		}
	}
	if !opp.Library.Contains(top) || opp.Library.Size() != 1 {
		t.Errorf("library %d cards, want only the top card left", opp.Library.Size())
	}
}

// s1110MemoryTestVisit rolls to visit and answers each name prompt in turn.
func s1110MemoryTestVisit(t *testing.T, g *game.Game, me *game.Player, names ...string) {
	t.Helper()
	effectstest.RollToVisit(t, g, me.ID)
	for _, n := range names {
		var prompt *game.PendingChoice
		for i := 0; i < 8 && prompt == nil; i++ {
			for _, c := range g.PendingChoices {
				if c != nil && c.Kind == game.PendingChoiceCardName && c.Chooser == me.ID {
					prompt = c
				}
			}
			if prompt == nil {
				effectstest.PassPriorityAroundTable(t, g)
			}
		}
		if prompt == nil {
			t.Fatalf("no name prompt for %q", n)
		}
		if err := g.ResolveCardNameChoice(prompt.ID, me.ID, n); err != nil {
			t.Fatalf("name %q: %v", n, err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func s1110Balloons(g *game.Game, who uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Controller == who && c.Name == "Balloon" {
			n++
		}
	}
	return n
}

// Named correctly in any order: the cards are turned face up and the prize
// is claimed (three Balloons, the Attraction sacrificed).
func TestS1110MemoryTestNamedCorrectlyClaimsThePrize(t *testing.T) {
	g, me, _, attraction, nonland, _, _ := s1110MemoryTestEnters(t)
	s1110MemoryTestVisit(t, g, me, "spell a", "Spell C", "Spell E", "Spell B", "Spell D")
	for _, id := range nonland {
		if c, ok := s1110Exiled(g, id); !ok || c.FaceDown {
			t.Errorf("card %v still face down after a correct naming", id)
		}
	}
	if n := s1110Balloons(g, me.ID); n != 3 {
		t.Errorf("%d Balloons, want 3", n)
	}
	if effectstest.OnBattlefieldByID(g, attraction) {
		t.Error("the Attraction was not sacrificed")
	}
}

// A wrong name: nothing turns face up and there is no prize, but the visitor
// has looked at the cards and knows them now.
func TestS1110MemoryTestWrongNameLooksButClaimsNothing(t *testing.T) {
	g, me, opp, attraction, nonland, _, _ := s1110MemoryTestEnters(t)
	s1110MemoryTestVisit(t, g, me, "Spell A", "Spell B", "Spell C", "Spell D", "Spell F")
	for _, id := range nonland {
		c, ok := s1110Exiled(g, id)
		if !ok || !c.FaceDown {
			t.Errorf("card %v turned face up after a wrong naming", id)
		}
		if !c.KnownBy[me.ID] || c.KnownBy[opp.ID] {
			t.Errorf("knowers %v, want only the visitor", c.KnownBy)
		}
	}
	if n := s1110Balloons(g, me.ID); n != 0 {
		t.Errorf("%d Balloons after a wrong naming", n)
	}
	if !effectstest.OnBattlefieldByID(g, attraction) {
		t.Error("the Attraction was sacrificed without the prize")
	}
}

// Naming one card twice is not naming them all.
func TestS1110MemoryTestEachNameNamesOneCard(t *testing.T) {
	g, me, _, _, _, _, _ := s1110MemoryTestEnters(t)
	s1110MemoryTestVisit(t, g, me, "Spell A", "Spell A", "Spell C", "Spell D", "Spell E")
	if n := s1110Balloons(g, me.ID); n != 0 {
		t.Errorf("%d Balloons with a repeated name", n)
	}
}
