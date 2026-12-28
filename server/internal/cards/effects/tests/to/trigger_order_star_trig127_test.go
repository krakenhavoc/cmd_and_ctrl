package teststo

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_star_trig127_test.go — trig127: Hellrider at a Star table
// (ADR 0252). A Star game ends with the first departure that leaves a
// player with both enemies out, so with its controller's last enemy and an
// ally both at 1 life, the order of Hellrider's two pings decides who wins:
// the enemy's first is its controller's win, the ally's first is the seat
// whose pair the ally completes. The batch asks.

// newStarCatalogGame is a started five-seat Star game at the active
// player's precombat main phase.
func newStarCatalogGame(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Star: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	for i := 0; i < game.StarSeats; i++ {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	return g
}

// starHellriderTable seats Hellrider and a vanilla creature for the active
// player a, with seat a+2 (an enemy) out, and sets the lives of the other
// enemy a+3 and the ally a+1. Seat a+4's enemies are a+1 and a+2.
func starHellriderTable(t *testing.T, enemyLife, allyLife int, enemyOut bool) (g *game.Game, me, enemy, ally *game.Player, hellrider, bear uuid.UUID) {
	t.Helper()
	g = newStarCatalogGame(t)
	a := g.Turn.ActiveSeat
	me = g.Seats[a]
	enemy, ally = g.Seats[(a+3)%5], g.Seats[(a+1)%5]
	g.WithWriteLock(func() {
		if enemyOut {
			g.Seats[(a+2)%5].Eliminated = true
		}
		enemy.Life, ally.Life = enemyLife, allyLife
	})
	hellrider = effectstest.B21Push(g, me.ID, "Hellrider", "Creature — Devil", i7754Hellrider, 3, 3)
	bear = effectstest.B21Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	return g, me, enemy, ally, hellrider, bear
}

func TestStarHellriderPingsAtAnEnemyAndAnAllyAskWhenTheOrderPicksTheWinner(t *testing.T) {
	g, _, enemy, ally, hellrider, bear := starHellriderTable(t, 1, 1, true)
	declareAt(t, g, map[uuid.UUID]uuid.UUID{hellrider: enemy.ID, bear: ally.ID})
	c := effectstest.TriggerOrderPrompt(g)
	if c == nil {
		t.Fatal("no trigger-order prompt: the order of the pings decides who wins the Star game")
	}
	if c.TriggerOrderWhy == "" {
		t.Error("the prompt says nothing about why it asks")
	}
}

// With nobody out yet, no single departure ends the game: both players
// leave in either order.
func TestStarHellriderPingsDoNotAskWhenNoDepartureEndsTheGame(t *testing.T) {
	g, _, enemy, ally, hellrider, bear := starHellriderTable(t, 1, 1, false)
	declareAt(t, g, map[uuid.UUID]uuid.UUID{hellrider: enemy.ID, bear: ally.ID})
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("a trigger-order prompt opened: %q", c.TriggerOrderWhy)
	}
}

// Nobody at 1 life: the pings take no one out, so the order can't show.
func TestStarHellriderPingsDoNotAskWhenNobodyCanLeave(t *testing.T) {
	g, _, enemy, ally, hellrider, bear := starHellriderTable(t, 10, 10, true)
	declareAt(t, g, map[uuid.UUID]uuid.UUID{hellrider: enemy.ID, bear: ally.ID})
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("a trigger-order prompt opened: %q", c.TriggerOrderWhy)
	}
}
