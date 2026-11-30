package game

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
)

// "Before you shuffle your deck to start the game, you may reveal this
// card from your deck and exile ... you drafted that isn't in your deck"
// (#6102, draft_pregame.go). CR 100.4b: "In limited play involving
// individual players, all cards in a player's card pool not included in
// their deck are in that player's sideboard."

const pregameOracle = "00000000-0000-4000-8000-00000000d6a1"

// pregameTable seats two players with a catalog that gives the card of
// pregameOracle the exile `x`; player 0's deck holds that card and its
// sideboard `side`. drafted gives both players a draft record.
func pregameTable(t *testing.T, x DraftPregameExile, drafted bool, side ...Card) (*Game, *Player) {
	t.Helper()
	prev := CatalogLookup
	CatalogLookup = func(key string) *CardDef {
		if key == pregameOracle {
			return &CardDef{DraftPregameExile: &x}
		}
		return nil
	}
	t.Cleanup(func() { CatalogLookup = prev })
	g := NewGame()
	for i := range 2 {
		deck := make([]Card, 20)
		for j := range deck {
			deck[j] = NewCard("filler", uuid.Nil)
		}
		if i == 0 {
			deck = append(deck, Card{InstanceID: uuid.New(), Name: "Savant", TypeLine: "Creature — Human Wizard", OracleID: pregameOracle})
			for _, s := range side {
				s.IsSideboard = true
				deck = append(deck, s)
			}
		}
		p, err := g.AddPlayer(fmt.Sprintf("P%d", i), deck)
		if err != nil {
			t.Fatal(err)
		}
		if drafted {
			if err := g.SetDraftRecord(p.ID, &DraftRecord{Seat: i}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatal(err)
	}
	return g, g.Seats[0]
}

func pregamePrompt(g *Game, p *Player) *PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceChooseCards && c.Chooser == p.ID {
			return c
		}
	}
	return nil
}

func sideCard(name, typeLine string) Card {
	return Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine}
}

func TestPregameExileWaitsForTheDealAndExilesTheDraftedCard(t *testing.T) {
	bolt := sideCard("Bolt", "Instant")
	bear := sideCard("Bear", "Creature — Bear")
	g, me := pregameTable(t, DraftPregameExile{InstantOrSorcery: true}, true, bolt, bear)
	if g.PendingDealSeat == nil || me.Hand.Size() != 0 {
		t.Fatal("the deal did not wait")
	}
	c := pregamePrompt(g, me)
	if c == nil || len(c.ChooseCards) != 1 || c.ChooseCards[0] != bolt.InstanceID {
		t.Fatalf("prompt %+v, want only the instant", c)
	}
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{bear.InstanceID}); err == nil {
		t.Fatal("a creature was accepted for an instant-or-sorcery exile")
	}
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{bolt.InstanceID}); err != nil {
		t.Fatal(err)
	}
	if g.PendingDealSeat != nil || me.Hand.Size() != OpeningHandSize {
		t.Fatal("the deal did not go on")
	}
	if !g.Exile.Contains(bolt.InstanceID) || len(me.SideboardCards()) != 1 {
		t.Fatal("the instant did not go from the sideboard to exile")
	}
	g.mu.RLock()
	got := g.DraftExiledWith(me.ID, "Savant")
	g.mu.RUnlock()
	if len(got) != 1 || got[0] != bolt.InstanceID {
		t.Fatalf("exiled with Savant: %v", got)
	}
}

// Declining exiles nothing and deals.
func TestPregameExileMayBeDeclined(t *testing.T) {
	bolt := sideCard("Bolt", "Instant")
	g, me := pregameTable(t, DraftPregameExile{InstantOrSorcery: true}, true, bolt)
	if err := g.ResolveChooseCards(pregamePrompt(g, me).ID, me.ID, nil); err != nil {
		t.Fatal(err)
	}
	if g.PendingDealSeat != nil || g.Exile.Contains(bolt.InstanceID) {
		t.Fatal("declining exiled or held the deal")
	}
}

// Outside a draft nobody is asked (#5724's blank value).
func TestPregameExileNeedsADraft(t *testing.T) {
	g, me := pregameTable(t, DraftPregameExile{InstantOrSorcery: true}, false, sideCard("Bolt", "Instant"))
	if g.PendingDealSeat != nil || pregamePrompt(g, me) != nil {
		t.Fatal("an undrafted deck was asked")
	}
}

// "Three or more": two are refused, and fewer than three candidates ask
// nothing.
func TestPregameExileThreeOrMore(t *testing.T) {
	a, b, c := sideCard("A", "Creature — Bear"), sideCard("B", "Creature — Bear"), sideCard("C", "Creature — Bear")
	g, me := pregameTable(t, DraftPregameExile{Creature: true, AtLeast: 3}, true, a, b, c)
	p := pregamePrompt(g, me)
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{a.InstanceID, b.InstanceID}); err == nil {
		t.Fatal("two cards were accepted")
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{a.InstanceID, b.InstanceID, c.InstanceID}); err != nil {
		t.Fatal(err)
	}
	g2, me2 := pregameTable(t, DraftPregameExile{Creature: true, AtLeast: 3}, true, sideCard("A", "Creature — Bear"), sideCard("B", "Creature — Bear"))
	if pregamePrompt(g2, me2) != nil || g2.PendingDealSeat != nil {
		t.Fatal("asked with only two candidates")
	}
}

// The next game of a match asks again: what was exiled is that game's.
func TestPregameExileIsAskedEachGame(t *testing.T) {
	bolt := sideCard("Bolt", "Instant")
	g, me := pregameTable(t, DraftPregameExile{InstantOrSorcery: true}, true, bolt)
	if err := g.ResolveChooseCards(pregamePrompt(g, me).ID, me.ID, []uuid.UUID{bolt.InstanceID}); err != nil {
		t.Fatal(err)
	}
	np := restartedPlayer(me)
	if np.Draft == nil || np.Draft.PregameAsked || len(np.Draft.Exiled) != 0 {
		t.Fatalf("the next game's record %+v, want it asked afresh", np.Draft)
	}
}
