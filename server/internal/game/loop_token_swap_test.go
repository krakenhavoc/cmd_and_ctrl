package game

import (
	"testing"

	"github.com/google/uuid"
)

// loop_token_swap_test.go — the cycle detector (ADR 0253) and a cost
// that sacrifices a token while the ability makes a different one.
// Warren Soultrader's "Pay 1 life, Sacrifice another creature: Create a
// Treasure token" under Cauldron of Essence (arena seed 16163016,
// golgari-reanimator, #10304) sacrificed a different creature token each time
// round and made a Treasure. The token total stayed the same and the
// shape leaves tokens out, so three iterations looked identical and the
// table was told "looks to be repeating a loop". The creature tokens
// are a stock it draws down: a finite repetition, not actions that
// "could be repeated indefinitely" (CR 732.1b). Tokens are now counted
// by name as well.

func pushNamedLoopToken(g *Game, controller uuid.UUID, name, typeLine string) {
	g.Battlefield.PushTop(Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, Owner: controller, Controller: controller})
}

// swapLoopToken sacrifices one of controller's tokens named `from` and
// makes one named `to`.
func swapLoopToken(t *testing.T, g *Game, controller uuid.UUID, from, to, toType string) {
	t.Helper()
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Controller == controller && c.Name == from && IsTokenPtr(c) {
			if _, err := g.Battlefield.Remove(c.InstanceID); err != nil {
				t.Fatalf("Remove: %v", err)
			}
			pushNamedLoopToken(g, controller, to, toType)
			return
		}
	}
}

// TestSacrificingADifferentCreatureTokenForATreasureIsNoLoop: twelve
// times round, each trading one of twenty Soldier tokens for a Treasure,
// and nothing is announced.
func TestSacrificingADifferentCreatureTokenForATreasureIsNoLoop(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0].ID
	for range 20 {
		pushLoopToken(g, me)
	}
	c := optionalFlowLoop(t, g, 12, func(g *Game, controller uuid.UUID) {
		swapLoopToken(t, g, controller, "Soldier", "Treasure", "Token Artifact — Treasure")
	})
	if c != nil {
		t.Fatalf("a repetition that sacrifices a different token each time was announced: %+v", c)
	}
	treasures := 0
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].Name == "Treasure" {
			treasures++
		}
	}
	if treasures < 6 {
		t.Fatalf("only %d Treasures made; the loop did not go round", treasures)
	}
}

// TestALoopThatTradesATokenForOneOfTheSameNameIsStillSeen: a loop that
// sacrifices a token and makes another of the same name each time round
// comes back to where it started, so it is an optional loop and the
// shortcut is offered.
func TestALoopThatTradesATokenForOneOfTheSameNameIsStillSeen(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0].ID
	pushLoopToken(g, me)
	c := optionalFlowLoop(t, g, 12, func(g *Game, controller uuid.UUID) {
		swapLoopToken(t, g, controller, "Soldier", "Soldier", loopTokenType)
	})
	if c == nil || c.Kind != LoopCycleOptional || c.Outcome != LoopCycleProposal {
		t.Fatalf("cycle %+v, want an optional loop proposed", c)
	}
}
