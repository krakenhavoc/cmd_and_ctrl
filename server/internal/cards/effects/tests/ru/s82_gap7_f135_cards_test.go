package testsru

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 GAP7 batch f135 (#6479): Rift, on seam S7-06's start-of-game
// question (game/starting_deck.go). The batch's other cards are skipped;
// see the commit message.

const f135RiftOracle = "497f00c7-8ba9-4b33-a46c-34549fdf487a"

func TestF135RiftIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(f135RiftOracle)
	if !ok || spec.Name != "Rift" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 || !spec.StartInOpeningHand {
		t.Fatalf("Rift: %+v %v", spec, ok)
	}
}

// f135Table seats two players with 20 fillers each, player 0's deck also
// holding Rift, and starts the game.
func f135Table(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := game.NewGame()
	rift := game.Card{InstanceID: uuid.New(), Name: "Rift", TypeLine: "Legendary Land", OracleID: f135RiftOracle}
	for i := range 2 {
		cards := make([]game.Card, 20)
		for j := range cards {
			cards[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if i == 0 {
			cards = append(cards, rift)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), cards); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g, g.Seats[0], rift.InstanceID
}

// "Before drawing your hand, you may start the game with Rift in your
// opening hand. If you do, draw one fewer card." The deal waits for the
// owner; yes puts Rift in the hand with six cards drawn, seven in all.
func TestF135RiftStartsInTheOpeningHand(t *testing.T) {
	g, me, rift := f135Table(t)
	if g.PendingDealSeat == nil || me.Hand.Size() != 0 {
		t.Fatal("the deal did not wait for Rift's question")
	}
	if err := g.KeepHand(me.ID); err == nil {
		t.Fatal("a hand was kept before the deal")
	}
	if effectstest.LatestOptionPickFor(g, g.Seats[1].ID) != nil {
		t.Fatal("the player without Rift was asked")
	}
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	if g.PendingDealSeat != nil {
		t.Fatal("the deal did not go on")
	}
	if !me.Hand.Contains(rift) || me.Hand.Size() != 7 || me.Library.Size() != 14 {
		t.Fatalf("hand %d (Rift in it: %v), library %d; want Rift and six drawn, library 14",
			me.Hand.Size(), me.Hand.Contains(rift), me.Library.Size())
	}
	if g.Seats[1].Hand.Size() != 7 {
		t.Fatal("the other player's hand changed")
	}
}

// "(Mulligans continue as normal.)": a mulligan shuffles Rift back and
// draws a full seven.
func TestF135RiftMulligansAsNormal(t *testing.T) {
	g, me, rift := f135Table(t)
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	if err := g.Mulligan(me.ID, 7); err != nil {
		t.Fatalf("Mulligan: %v", err)
	}
	if me.Hand.Size() != 7 || me.Library.Size() != 14 {
		t.Fatalf("after a mulligan hand %d, library %d; want 7 and 14", me.Hand.Size(), me.Library.Size())
	}
	inHand, inLib := me.Hand.Contains(rift), me.Library.Contains(rift)
	if inHand == inLib {
		t.Fatalf("Rift in hand %v, in library %v", inHand, inLib)
	}
}

// Declining draws seven from the library as usual.
func TestF135RiftMayBeDeclined(t *testing.T) {
	g, me, _ := f135Table(t)
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	if g.PendingDealSeat != nil || me.Hand.Size() != 7 || me.Library.Size() != 14 {
		t.Fatalf("declining: pending %v, hand %d, library %d", g.PendingDealSeat, me.Hand.Size(), me.Library.Size())
	}
}

// "Rift enters tapped. {T}: Add {C}."
func TestF135RiftEntersTappedAndTapsForColorless(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.PlayLandFromHand(t, g, "Rift", f135RiftOracle)
	if !effectstest.IsTapped(g, id) {
		t.Fatal("Rift entered untapped")
	}
	active := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].Tapped = false
			}
		}
	})
	effectstest.TapForMana(t, g, active.ID, id)
	if got := effectstest.PoolColors(active); len(got) != 1 || got[0] != "C" {
		t.Fatalf("pool %v, want one {C}", got)
	}
}

// The seam's catalog helpers: NotFromYourStartingDeck reads the card's
// provenance for the caster, and OwnedCardsNamed finds the owner's cards
// by name in the game's zones.
func TestF135StartingDeckHelpers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	deck := game.Card{InstanceID: uuid.New(), Name: "Bear Cub", Owner: me.ID, Controller: me.ID}
	made := game.Card{InstanceID: uuid.New(), Name: "Bear Cub", Owner: me.ID, Controller: me.ID, NotFromStartingDeck: true}
	g.WithWriteLock(func() {
		me.Hand.PushTop(deck)
		me.Graveyard.PushTop(made)
		if effects.NotFromYourStartingDeck(g, me.ID, deck) {
			t.Error("a deck card read as not from the starting deck")
		}
		if !effects.NotFromYourStartingDeck(g, me.ID, made) {
			t.Error("a marked card read as from the starting deck")
		}
		if !effects.NotFromYourStartingDeck(g, opp.ID, deck) {
			t.Error("another player's card read as from the caster's starting deck")
		}
		if got := effects.OwnedCardsNamed(g, me.ID, "Bear Cub"); len(got) != 2 {
			t.Errorf("owned Bear Cubs %v, want 2", got)
		}
		if got := effects.OwnedCardsNamed(g, opp.ID, "Bear Cub"); len(got) != 0 {
			t.Errorf("the opponent owns Bear Cubs %v", got)
		}
	})
}
