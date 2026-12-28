package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_tesak_8729_test.go — #8729 (data127, seed 12710301
// turns 9 and 11): Tesak, Judith's Hellhound's "add {R} for each attacking
// creature" was a closure, so every batch it sat in asked "The game can't
// yet compare Tesak's trigger with the others". It now declares the count
// (FootprintAddMana with PerAttacker), which reads the whole set of
// attackers as it resolves.

const i8729Tesak = "4117e428-0c78-4dea-9019-dd1836fbb03e"

// Tesak and Giggling Skitterspike (power 3) attack: the Skitterspike's
// damage to each opponent changes no attacker, so the batch goes on, and
// Tesak adds {R}{R} for the two of them.
func TestTesakBesideSkitterspikeDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	tesak := effectstest.B21Push(g, me.ID, "Tesak, Judith's Hellhound", "Legendary Creature — Elemental Dog", i8729Tesak, 3, 3)
	spike := pushSkitterspike8659(g, me.ID, 3)
	theirLife := opp.Life
	declareAt(t, g, map[uuid.UUID]uuid.UUID{tesak: opp.ID, spike: opp.ID})
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("a trigger-order prompt opened: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if opp.Life != theirLife-3 {
		t.Errorf("opponent's life %d, want %d", opp.Life, theirLife-3)
	}
	red := 0
	for _, u := range me.ManaPool.Units() {
		if u.Color == "R" {
			red++
		}
	}
	if red != 2 || me.ManaPool.Total() != 2 {
		t.Errorf("mana pool %+v, want {R}{R}: one for each attacking creature", me.ManaPool.Units())
	}
}

// Soaring Lightbringer's Glimmer enters attacking, and Tesak counts the
// attackers as it resolves: {R}{R} or {R}{R}{R} by the order, so the batch
// still asks.
func TestTesakBesideAnAttackingTokenStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Soaring Lightbringer", "Enchantment Creature — Bird Glimmer", t82LightbringerOracle, 4, 5)
	tesak := effectstest.B12Push(g, me.ID, "Tesak, Judith's Hellhound", "Legendary Creature — Elemental Dog", i8729Tesak, 3, 3)
	if ch := t82Attack(t, g, me, []uuid.UUID{opp.ID}, tesak); ch == nil {
		t.Fatal("Lightbringer's Glimmer beside Tesak's count of attackers did not ask")
	}
}
