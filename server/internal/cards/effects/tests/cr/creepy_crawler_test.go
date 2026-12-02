package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const creepyCrawlerOracle = "def02469-f0da-45d1-805d-9eb68d405829"

// creepyTable is the first seat with a Creepy Crawler and two opponents
// with a card in hand each.
func creepyTable(t *testing.T) (*game.Game, *game.Player, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp, other := effectstest.BlbB1Seats(g)
	crawler := effectstest.B12Push(g, me.ID, "Creepy Crawler", "Creature — Spider", creepyCrawlerOracle, 2, 4)
	effectstest.PushCatalogHandCard(opp, "Opp Card", "Instant", "")
	effectstest.PushCatalogHandCard(other, "Other Card", "Instant", "")
	return g, me, opp, other, crawler
}

// creepyHit deals the Crawler's combat damage to `victim` and reports
// whether the trigger made them discard and its controller draw.
func creepyHit(t *testing.T, g *game.Game, me *game.Player, crawler uuid.UUID, victim *game.Player) bool {
	t.Helper()
	hand := me.Hand.Size()
	effectstest.DealCombatDamage(g, me.ID, crawler, victim.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.DiscardOwed(g, victim.ID) != 1 {
		return false
	}
	effectstest.AnswerDiscard(t, g, victim.ID, victim.Hand.Cards[0].InstanceID)
	effectstest.PassPriorityAroundTable(t, g)
	return me.Hand.Size()-hand == 1
}

func TestCreepyCrawlerDoesNothingToAPlayerWhoIsNotAfraid(t *testing.T) {
	g, me, opp, _, crawler := creepyTable(t)
	if creepyHit(t, g, me, crawler, opp) {
		t.Error("the trigger fired against a player who is not afraid")
	}
}

func TestCreepyCrawlerAnEnchantmentEnteringFrightensEveryOpponent(t *testing.T) {
	g, me, opp, other, crawler := creepyTable(t)
	effectstest.EnterFromHand(t, g, me.ID, "Spooky Totem", "Enchantment", "")
	if !creepyHit(t, g, me, crawler, opp) {
		t.Error("an opponent was not afraid after an enchantment entered under your control")
	}
	if !creepyHit(t, g, me, crawler, other) {
		t.Error("the other opponent was not afraid after an enchantment entered under your control")
	}
}

func TestCreepyCrawlerAnOpponentsEnchantmentFrightensNobody(t *testing.T) {
	g, me, opp, _, crawler := creepyTable(t)
	effectstest.EnterFromHand(t, g, opp.ID, "Their Totem", "Enchantment", "")
	if creepyHit(t, g, me, crawler, opp) {
		t.Error("an enchantment entering under an opponent's control made them afraid of you")
	}
}

func TestCreepyCrawlerAHorrorAttackingFrightensOnlyThePlayerItAttacked(t *testing.T) {
	g, me, opp, other, crawler := creepyTable(t)
	horror := effectstest.B12Creature(g, me.ID, "Old Horror", "Creature — Horror", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(horror, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	if !creepyHit(t, g, me, crawler, opp) {
		t.Error("the attacked player was not afraid")
	}
	if creepyHit(t, g, me, crawler, other) {
		t.Error("a player the Horror did not attack was afraid")
	}
}

func TestCreepyCrawlerAnEnchantmentCreatureAttackingFrightens(t *testing.T) {
	g, me, opp, _, crawler := creepyTable(t)
	spirit := effectstest.B12Creature(g, me.ID, "Nyx Spirit", "Enchantment Creature — Spirit", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(spirit, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	if !creepyHit(t, g, me, crawler, opp) {
		t.Error("an enchantment creature's attack did not frighten the player it attacked")
	}
}
