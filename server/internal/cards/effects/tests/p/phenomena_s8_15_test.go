package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// phenomena_s8_15_test.go — Year-End Review (S82 GAP8 batch g029, seam
// S8-15, #6479), played through the real encounter as the S7-01 phenomena
// are.

var phYearEndReview = effectstest.PlaneFixture{Oracle: "370e2b01-5d06-4c9e-9a78-85082afb71d4", Name: "Year-End Review", TypeLine: "Phenomenon"}

func TestS815YearEndReviewIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, phYearEndReview)
}

// yerAnswer answers the open choose_cards prompt of `p` with `picks`.
func yerAnswer(t *testing.T, g *game.Game, p uuid.UUID, picks ...uuid.UUID) {
	t.Helper()
	pick := effectstest.ChooseCardsChoiceFor(g, p)
	if pick == nil {
		t.Fatalf("no choose-cards prompt for %s: %+v", p, g.PendingChoices)
	}
	if err := g.ResolveChooseCards(pick.ID, p, picks); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
}

func TestS815YearEndReviewPromotesOneCardPerPlayerInTurn(t *testing.T) {
	g, _ := encounterPhenomenon(t, phYearEndReview)
	order := make([]*game.Player, 0, len(g.Seats))
	for i := range g.Seats {
		order = append(order, g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)])
	}
	active, second, third, fourth := order[0], order[1], order[2], order[3]
	// The active player promotes a creature they own on the battlefield
	// and puts it into the command zone.
	bear := effectstest.PushVanillaCreature(g, active.ID, "Bear", 2, 2)
	// The second reveals one from their hand and keeps it there.
	inHand := uuid.New()
	g.WithWriteLock(func() {
		second.Hand.PushTop(game.Card{InstanceID: inHand, Name: "Hand Wolf", TypeLine: "Creature — Wolf", Owner: second.ID, Controller: second.ID})
	})
	// The third takes one from their graveyard to the command zone.
	dead := uuid.New()
	g.WithWriteLock(func() {
		third.Graveyard.PushTop(game.Card{InstanceID: dead, Name: "Dead Elk", TypeLine: "Creature — Elk", Owner: third.ID, Controller: third.ID})
	})
	// The fourth's token is not a card and is never offered.
	token := effectstest.PushToken(g, fourth.ID, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1})

	effectstest.PassPriorityAroundTable(t, g)

	// One question at a time, in APNAP order.
	if effectstest.ChooseCardsChoiceFor(g, second.ID) != nil {
		t.Fatal("the second player was asked before the active player answered")
	}
	yerAnswer(t, g, active.ID, bear)
	yerAnswer(t, g, active.ID, bear)
	yerAnswer(t, g, second.ID, inHand)
	yerAnswer(t, g, second.ID)
	yerAnswer(t, g, third.ID, dead)
	yerAnswer(t, g, third.ID, dead)
	if pick := effectstest.ChooseCardsChoiceFor(g, fourth.ID); pick != nil {
		for _, id := range pick.ChooseCards {
			if id == token {
				t.Error("a token was offered for promotion")
			}
		}
		yerAnswer(t, g, fourth.ID)
	}
	g.RunStateChecksForTest()
	requirePlaneswalkedAway(t, g, phYearEndReview)

	if !active.Command.Contains(bear) {
		t.Error("the active player's new commander is not in their command zone")
	}
	if !second.Hand.Contains(inHand) {
		t.Error("the revealed card left its owner's hand")
	}
	if !third.Command.Contains(dead) {
		t.Error("the graveyard card is not in its owner's command zone")
	}
	g.ReadSnapshot(func() {
		for _, id := range []uuid.UUID{bear, inHand, dead} {
			if c, ok := g.LookupCardForEffect(id); !ok || !c.IsCommander {
				t.Errorf("%s was not promoted to commander", id)
			}
		}
		if active.CommanderCasts[bear] != 0 {
			t.Error("a new commander starts with a tax of {0}")
		}
	})
}

// Choosing nothing changes nothing.
func TestS815YearEndReviewMayBeDeclined(t *testing.T) {
	g, _ := encounterPhenomenon(t, phYearEndReview)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	yerAnswer(t, g, me.ID)
	for i := 1; i < len(g.Seats); i++ {
		p := g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)]
		if effectstest.ChooseCardsChoiceFor(g, p.ID) != nil {
			yerAnswer(t, g, p.ID)
		}
	}
	g.RunStateChecksForTest()
	requirePlaneswalkedAway(t, g, phYearEndReview)
	g.ReadSnapshot(func() {
		if c, ok := g.LookupCardForEffect(bear); !ok || c.IsCommander || !g.Battlefield.Contains(bear) {
			t.Error("declining promoted or moved the creature")
		}
	})
}
