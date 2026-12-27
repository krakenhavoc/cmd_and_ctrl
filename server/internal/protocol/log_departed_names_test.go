package protocol

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// threeSeatActiveGame is a game that one departure does not end.
func threeSeatActiveGame(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := range 3 {
		deck := make([]game.Card, 10)
		for j := range deck {
			deck[j] = game.NewCard(fmt.Sprintf("Filler %d", j+1), uuid.Nil)
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g
}

// A player who leaves the game takes every card they own with them (CR
// 800.4a). The lines the log already has about those cards keep their
// names, for every viewer, whether or not the log had been read before.
func TestLogKeepsTheNamesOfADepartedPlayersCards(t *testing.T) {
	for _, readBefore := range []bool{false, true} {
		g := threeSeatActiveGame(t)
		leaver := g.Seats[1]
		seer := battlefieldCard(t, g, "Viscera Seer", "Creature — Vampire Wizard", leaver.ID)
		hidden := leaver.Library.Cards[0].InstanceID
		g.WithWriteLock(func() {
			if err := g.AddCounterForEffect(seer, "+1/+1", 1); err != nil {
				t.Fatalf("AddCounterForEffect: %v", err)
			}
			// A line about a card nobody has seen.
			for i := range leaver.Library.Cards {
				leaver.Library.Cards[i].Name = "Secret Card"
			}
			g.EmitEvent(game.Event{Kind: game.EventCounterPlaced, Actor: leaver.ID, CardID: hidden, Label: "+1/+1", Amount: 1})
		})
		if readBefore {
			logTextsFor(g)
		}
		if err := g.Concede(leaver.ID); err != nil {
			t.Fatalf("Concede: %v", err)
		}
		if _, ok := g.LookupCardForEffect(seer); ok {
			t.Fatal("the departed player's creature is still in the game")
		}
		for viewer, texts := range logTextsFor(g) {
			joined := strings.Join(texts, "\n")
			if !strings.Contains(joined, "Viscera Seer now has 1 +1/+1 counter") {
				t.Errorf("readBefore=%v, viewer %s: the line lost the card's name:\n%s", readBefore, viewer, joined)
			}
			if strings.Contains(joined, "Secret Card") {
				t.Errorf("readBefore=%v, viewer %s: a card nobody had seen is named:\n%s", readBefore, viewer, joined)
			}
		}
	}
}

// The names are captured only for cards every seat could identify: a
// face-down permanent and an unseen hand are not among them.
func TestDepartureNamesOnlyPublicCards(t *testing.T) {
	g := threeSeatActiveGame(t)
	leaver := g.Seats[1]
	open := battlefieldCard(t, g, "Grizzly Bears", "Creature — Bear", leaver.ID)
	secret := battlefieldCard(t, g, "Secret Card", "Creature — Bear", leaver.ID)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == secret {
				g.Battlefield.Cards[i].FaceDown = true
			}
		}
	})
	if err := g.Concede(leaver.ID); err != nil {
		t.Fatalf("Concede: %v", err)
	}
	var names map[uuid.UUID]string
	for _, e := range g.Events {
		if e.Kind == game.EventPlayerEliminated {
			names = e.PublicNames
		}
	}
	if len(names) != 1 || names[open] != "Grizzly Bears" {
		t.Errorf("the departure names %v, want only the face-up Grizzly Bears", names)
	}
}
