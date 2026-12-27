package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 805.4, 805.4a (ADR 0248 §7, slice 2c): under shared team turns the
// active team's turn is each of its players' turn. The beginning of
// combat is announced once, naming the active seat, so a teammate's "at
// the beginning of combat on your turn" (StepBegan with yours set, 79
// catalog rows) must match that one event. An opposing player's must not.
func TestTeammatesBeginningOfCombatOnYourTurnTriggers(t *testing.T) {
	g := newTwoHeadedGiantCatalogGame(t)
	ours, theirs := teamsOf(g)
	active := g.Seats[g.Turn.ActiveSeat].ID
	ev := game.Event{Kind: game.EventStepBegan, Step: game.StepBeginCombat, Actor: active}
	cond := effects.StepBegan(game.StepBeginCombat, true)
	card := func(controller uuid.UUID) *game.Card {
		c := game.NewCard("test-begin-combat", controller)
		c.Controller = controller
		return &c
	}
	for _, s := range ours {
		if !cond(ev, card(g.Seats[s].ID), game.Characteristic{}, g) {
			t.Errorf("active team seat %d: its beginning-of-combat-on-your-turn trigger did not match", s)
		}
	}
	for _, s := range theirs {
		if cond(ev, card(g.Seats[s].ID), game.Characteristic{}, g) {
			t.Errorf("nonactive seat %d: its beginning-of-combat-on-your-turn trigger matched the other team's combat", s)
		}
	}
	// Without the yours restriction ("at the beginning of each combat")
	// every player's matches, as before.
	if !effects.StepBegan(game.StepBeginCombat, false)(ev, card(g.Seats[theirs[0]].ID), game.Characteristic{}, g) {
		t.Error("an each-combat trigger did not match")
	}
}

// A free-for-all table keeps the old reading: only the active player's.
func TestFreeForAllBeginningOfCombatOnYourTurnIsTheActivePlayersOnly(t *testing.T) {
	g := game.NewGame()
	for i := 0; i < 4; i++ {
		deck := []game.Card{game.NewCard("basic-filler", uuid.Nil)}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	active := g.Seats[0].ID
	ev := game.Event{Kind: game.EventStepBegan, Step: game.StepBeginCombat, Actor: active}
	other := game.NewCard("test-begin-combat", g.Seats[1].ID)
	other.Controller = g.Seats[1].ID
	if effects.StepBegan(game.StepBeginCombat, true)(ev, &other, game.Characteristic{}, g) {
		t.Error("another player's beginning-of-combat-on-your-turn trigger matched at a free-for-all table")
	}
}
